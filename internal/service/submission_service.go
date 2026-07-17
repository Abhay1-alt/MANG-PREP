// Package service contains business logic for the Mango Prep platform.
package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/mango-prep/mango-prep/internal/model"
	"github.com/mango-prep/mango-prep/internal/repository"
	"github.com/mango-prep/mango-prep/internal/sandbox"
)

// SubmissionService handles code submission and execution logic.
type SubmissionService struct {
	submissionRepo *repository.SubmissionRepository
	problemRepo    *repository.ProblemRepository
	testCaseRepo   *repository.TestCaseRepository
	sandboxClient  *sandbox.Client
}

// NewSubmissionService creates a new SubmissionService.
func NewSubmissionService(
	submissionRepo *repository.SubmissionRepository,
	problemRepo *repository.ProblemRepository,
	testCaseRepo *repository.TestCaseRepository,
	sandboxClient *sandbox.Client,
) *SubmissionService {
	return &SubmissionService{
		submissionRepo: submissionRepo,
		problemRepo:    problemRepo,
		testCaseRepo:   testCaseRepo,
		sandboxClient:  sandboxClient,
	}
}

// Submit creates a submission, executes it against test cases, and returns the result.
func (s *SubmissionService) Submit(ctx context.Context, userID uuid.UUID, req *model.SubmitCodeRequest) (*model.Submission, error) {
	// Verify the problem exists
	_, err := s.problemRepo.GetByID(ctx, req.ProblemID)
	if err != nil {
		return nil, fmt.Errorf("problem not found: %w", err)
	}

	// Create the submission in pending state
	sub := &model.Submission{
		UserID:    userID,
		ProblemID: req.ProblemID,
		Language:  req.Language,
		Code:      req.Code,
		Status:    model.StatusPending,
	}
	if err := s.submissionRepo.Create(ctx, sub); err != nil {
		return nil, fmt.Errorf("creating submission: %w", err)
	}

	// Get all test cases (including hidden ones for judging)
	testCases, err := s.testCaseRepo.GetByProblemID(ctx, req.ProblemID, true)
	if err != nil {
		return nil, fmt.Errorf("getting test cases: %w", err)
	}

	// Run code against each test case
	var testResults []model.TestResult
	allPassed := true
	var totalRuntimeMS int
	var maxMemoryKB int
	var finalStatus model.SubmissionStatus

	for _, tc := range testCases {
		execResult, err := s.sandboxClient.Execute(ctx, &sandbox.ExecutionRequest{
			Language:      string(req.Language),
			Code:          req.Code,
			Stdin:         tc.Input,
			TimeoutMS:     10000,
			MemoryLimitMB: 256,
		})
		if err != nil {
			// Sandbox error — mark as runtime error
			runtimeMS := 0
			memoryKB := 0
			_ = s.submissionRepo.UpdateResult(ctx, sub.ID, model.StatusRuntimeError, &runtimeMS, &memoryKB, "", err.Error(), nil)
			sub.Status = model.StatusRuntimeError
			sub.Stderr = err.Error()
			return sub, nil
		}

		// Check for compilation/runtime errors
		if execResult.ExitCode != 0 {
			if strings.Contains(execResult.Stderr, "compilation") || strings.Contains(execResult.Stderr, "SyntaxError") {
				finalStatus = model.StatusCompilationError
			} else {
				finalStatus = model.StatusRuntimeError
			}
			runtimeMS := execResult.RuntimeMS
			memoryKB := execResult.MemoryKB
			_ = s.submissionRepo.UpdateResult(ctx, sub.ID, finalStatus, &runtimeMS, &memoryKB, execResult.Stdout, execResult.Stderr, nil)
			sub.Status = finalStatus
			sub.Stdout = execResult.Stdout
			sub.Stderr = execResult.Stderr
			return sub, nil
		}

		actualOutput := strings.TrimSpace(execResult.Stdout)
		expectedOutput := strings.TrimSpace(tc.ExpectedOutput)
		passed := actualOutput == expectedOutput

		testResults = append(testResults, model.TestResult{
			TestCaseID: tc.ID,
			Passed:     passed,
			Input:      tc.Input,
			Expected:   expectedOutput,
			Actual:     actualOutput,
			RuntimeMS:  execResult.RuntimeMS,
		})

		totalRuntimeMS += execResult.RuntimeMS
		if execResult.MemoryKB > maxMemoryKB {
			maxMemoryKB = execResult.MemoryKB
		}

		if !passed {
			allPassed = false
		}
	}

	if allPassed {
		finalStatus = model.StatusAccepted
	} else {
		finalStatus = model.StatusWrongAnswer
	}

	// Update submission with results
	_ = s.submissionRepo.UpdateResult(ctx, sub.ID, finalStatus, &totalRuntimeMS, &maxMemoryKB, "", "", testResults)

	sub.Status = finalStatus
	sub.RuntimeMS = &totalRuntimeMS
	sub.MemoryKB = &maxMemoryKB
	sub.TestResults = testResults

	return sub, nil
}

// RunCode executes code with custom input (no test cases, no saving).
func (s *SubmissionService) RunCode(ctx context.Context, req *model.RunCodeRequest) (*model.RunCodeResponse, error) {
	execResult, err := s.sandboxClient.Execute(ctx, &sandbox.ExecutionRequest{
		Language:      string(req.Language),
		Code:          req.Code,
		Stdin:         req.Stdin,
		TimeoutMS:     10000,
		MemoryLimitMB: 256,
	})
	if err != nil {
		return nil, fmt.Errorf("executing code: %w", err)
	}

	return &model.RunCodeResponse{
		Stdout:    execResult.Stdout,
		Stderr:    execResult.Stderr,
		ExitCode:  execResult.ExitCode,
		RuntimeMS: execResult.RuntimeMS,
		MemoryKB:  execResult.MemoryKB,
	}, nil
}

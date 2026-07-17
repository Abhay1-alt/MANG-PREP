// Seed script for Mango Prep platform.
// Seeds the database with curated problems and test cases.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type SeedProblem struct {
	Title       string            `json:"title"`
	Slug        string            `json:"slug"`
	Description string            `json:"description"`
	Difficulty  string            `json:"difficulty"`
	Tags        []string          `json:"tags"`
	Constraints string            `json:"constraints"`
	StarterCode map[string]string `json:"starter_code"`
	Editorial   string            `json:"editorial"`
	TestCases   []SeedTestCase    `json:"test_cases"`
}

type SeedTestCase struct {
	Input    string `json:"input"`
	Expected string `json:"expected"`
	IsHidden bool   `json:"is_hidden"`
}

func main() {
	_ = godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://mangoprep:mangoprep_dev@localhost:5432/mangoprep?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	log.Println("Connected to database. Starting seeding...")

	problems := getSeedProblems()

	for _, p := range problems {
		// Check if problem already exists
		var exists bool
		err = pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM problems WHERE slug = $1)", p.Slug).Scan(&exists)
		if err != nil {
			log.Fatalf("Failed to check if problem exists: %v", err)
		}

		if exists {
			log.Printf("Problem %s already exists, skipping...", p.Title)
			continue
		}

		// Insert problem
		problemID := uuid.New()
		starterCodeJSON, err := json.Marshal(p.StarterCode)
		if err != nil {
			log.Fatalf("Failed to marshal starter code: %v", err)
		}

		query := `
			INSERT INTO problems (id, title, slug, description, difficulty, tags, constraints, starter_code, editorial)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

		_, err = pool.Exec(ctx, query,
			problemID, p.Title, p.Slug, p.Description, p.Difficulty, p.Tags, p.Constraints, starterCodeJSON, p.Editorial,
		)
		if err != nil {
			log.Fatalf("Failed to insert problem %s: %v", p.Title, err)
		}

		log.Printf("Inserted problem: %s", p.Title)

		// Insert test cases
		for idx, tc := range p.TestCases {
			tcQuery := `
				INSERT INTO test_cases (id, problem_id, input, expected_output, is_hidden, order_index)
				VALUES ($1, $2, $3, $4, $5, $6)`

			_, err = pool.Exec(ctx, tcQuery,
				uuid.New(), problemID, tc.Input, tc.Expected, tc.IsHidden, idx,
			)
			if err != nil {
				log.Fatalf("Failed to insert test case for problem %s: %v", p.Title, err)
			}
		}
	}

	log.Println("Database seeded successfully!")
}

func getSeedProblems() []SeedProblem {
	return []SeedProblem{
		{
			Title:       "Two Sum",
			Slug:        "two-sum",
			Description: "<p>Given an array of integers <code>nums</code> and an integer <code>target</code>, return <i>indices of the two numbers such that they add up to <code>target</code></i>.</p><p>You may assume that each input would have <b>exactly one solution</b>, and you may not use the same element twice.</p>",
			Difficulty:  "easy",
			Tags:        []string{"arrays", "hash-maps"},
			Constraints: "<p><code>2 <= nums.length <= 10<sup>4</sup></code></p><p><code>-10<sup>9</sup> <= nums[i] <= 10<sup>9</sup></code></p>",
			StarterCode: map[string]string{
				"python":     "def twoSum(nums, target):\n    # Write your code here\n    pass",
				"javascript": "function twoSum(nums, target) {\n    // Write your code here\n}",
				"go":         "package main\n\nfunc twoSum(nums []int, target int) []int {\n    return nil\n}",
				"cpp":        "#include <vector>\n\nclass Solution {\npublic:\n    std::vector<int> twoSum(std::vector<int>& nums, int target) {\n        return {};\n    }\n};",
				"java":       "import java.util.*;\n\npublic class Solution {\n    public int[] twoSum(int[] nums, int target) {\n        return new int[0];\n    }\n}",
			},
			Editorial: "<p>The optimal approach is to use a Hash Map to record complement values as we iterate through the list.</p>",
			TestCases: []SeedTestCase{
				{Input: "2 7 11 15\n9", Expected: "0 1", IsHidden: false},
				{Input: "3 2 4\n6", Expected: "1 2", IsHidden: false},
				{Input: "3 3\n6", Expected: "0 1", IsHidden: true},
			},
		},
		{
			Title:       "Valid Parentheses",
			Slug:        "valid-parentheses",
			Description: "<p>Given a string <code>s</code> containing just the characters <code>'('</code>, <code>')'</code>, <code>'{'</code>, <code>'}'</code>, <code>'['</code> and <code>']'</code>, determine if the input string is valid.</p>",
			Difficulty:  "easy",
			Tags:        []string{"stacks", "strings"},
			Constraints: "<p><code>1 <= s.length <= 10<sup>4</sup></code></p>",
			StarterCode: map[string]string{
				"python":     "def isValid(s):\n    # Write your code here\n    pass",
				"javascript": "function isValid(s) {\n    // Write your code here\n}",
				"go":         "package main\n\nfunc isValid(s string) bool {\n    return false\n}",
				"cpp":        "#include <string>\n\nclass Solution {\npublic:\n    bool isValid(std::string s) {\n        return false;\n    }\n};",
				"java":       "public class Solution {\n    public boolean isValid(String s) {\n        return false;\n    }\n}",
			},
			Editorial: "<p>Use a stack. Push opening brackets on the stack and pop to check corresponding matching brackets when a closing bracket is encountered.</p>",
			TestCases: []SeedTestCase{
				{Input: "()", Expected: "true", IsHidden: false},
				{Input: "()[]{}", Expected: "true", IsHidden: false},
				{Input: "(]", Expected: "false", IsHidden: false},
				{Input: "([)]", Expected: "false", IsHidden: true},
			},
		},
		{
			Title:       "Merge Sorted Array",
			Slug:        "merge-sorted-array",
			Description: "<p>You are given two integer arrays <code>nums1</code> and <code>nums2</code>, sorted in non-decreasing order, and two integers <code>m</code> and <code>n</code>, representing the number of elements in <code>nums1</code> and <code>nums2</code> respectively.</p><p>Merge <code>nums2</code> into <code>nums1</code> as one sorted array.</p>",
			Difficulty:  "easy",
			Tags:        []string{"arrays", "two-pointers"},
			Constraints: "<p><code>nums1.length == m + n</code></p>",
			StarterCode: map[string]string{
				"python":     "def merge(nums1, m, nums2, n):\n    # Modify nums1 in-place\n    pass",
				"javascript": "function merge(nums1, m, nums2, n) {\n    // Modify nums1 in-place\n}",
				"go":         "package main\n\nfunc merge(nums1 []int, m int, nums2 []int, n int) {\n    // Modify nums1 in-place\n}",
				"cpp":        "#include <vector>\n\nclass Solution {\npublic:\n    void merge(std::vector<int>& nums1, int m, std::vector<int>& nums2, int n) {\n        \n    }\n};",
				"java":       "public class Solution {\n    public void merge(int[] nums1, int m, int[] nums2, int n) {\n        \n    }\n}",
			},
			Editorial: "<p>Work backwards from the end of the arrays using two pointers to place elements in the correct order in nums1 from back to front without using extra space.</p>",
			TestCases: []SeedTestCase{
				{Input: "1 2 3 0 0 0\n3\n2 5 6\n3", Expected: "1 2 2 3 5 6", IsHidden: false},
				{Input: "1\n1\n\n0", Expected: "1", IsHidden: false},
				{Input: "0\n0\n1\n1", Expected: "1", IsHidden: true},
			},
		},
		{
			Title:       "Binary Search",
			Slug:        "binary-search",
			Description: "<p>Given an array of integers <code>nums</code> which is sorted in ascending order, and an integer <code>target</code>, write a function to search <code>target</code> in <code>nums</code>. If <code>target</code> exists, then return its index. Otherwise, return <code>-1</code>.</p>",
			Difficulty:  "easy",
			Tags:        []string{"search", "arrays"},
			Constraints: "<p><code>1 <= nums.length <= 10<sup>4</sup></code></p>",
			StarterCode: map[string]string{
				"python":     "def search(nums, target):\n    # Write your code here\n    pass",
				"javascript": "function search(nums, target) {\n    // Write your code here\n}",
				"go":         "package main\n\nfunc search(nums []int, target int) int {\n    return -1\n}",
				"cpp":        "#include <vector>\n\nclass Solution {\npublic:\n    int search(std::vector<int>& nums, int target) {\n        return -1;\n    }\n};",
				"java":       "public class Solution {\n    public int search(int[] nums, int target) {\n        return -1;\n    }\n}",
			},
			Editorial: "<p>Standard divide-and-conquer strategy using low and high pointers.</p>",
			TestCases: []SeedTestCase{
				{Input: "-1 0 3 5 9 12\n9", Expected: "4", IsHidden: false},
				{Input: "-1 0 3 5 9 12\n2", Expected: "-1", IsHidden: false},
				{Input: "5\n5", Expected: "0", IsHidden: true},
			},
		},
		{
			Title:       "Reverse Linked List",
			Slug:        "reverse-linked-list",
			Description: "<p>Given the <code>head</code> of a singly linked list, reverse the list, and return <i>the reversed list</i>.</p>",
			Difficulty:  "easy",
			Tags:        []string{"linked-lists"},
			Constraints: "<p>The number of nodes in the list is the range <code>[0, 5000]</code>.</p>",
			StarterCode: map[string]string{
				"python":     "def reverseList(head):\n    # Write your code here\n    pass",
				"javascript": "function reverseList(head) {\n    // Write your code here\n}",
				"go":         "package main\n\nfunc reverseList(head *ListNode) *ListNode {\n    return nil\n}",
				"cpp":        "class Solution {\npublic:\n    ListNode* reverseList(ListNode* head) {\n        return nullptr;\n    }\n};",
				"java":       "public class Solution {\n    public ListNode reverseList(ListNode head) {\n        return null;\n    }\n}",
			},
			Editorial: "<p>Use iterative or recursive pointer manipulation using prev, curr, and next variables.</p>",
			TestCases: []SeedTestCase{
				{Input: "1 2 3 4 5", Expected: "5 4 3 2 1", IsHidden: false},
				{Input: "1 2", Expected: "2 1", IsHidden: false},
				{Input: "", Expected: "", IsHidden: true},
			},
		},
		{
			Title:       "Maximum Subarray",
			Slug:        "maximum-subarray",
			Description: "<p>Given an integer array <code>nums</code>, find the subarray with the largest sum, and return <i>its sum</i>.</p>",
			Difficulty:  "medium",
			Tags:        []string{"dynamic-programming", "arrays"},
			Constraints: "<p><code>1 <= nums.length <= 10<sup>5</sup></code></p>",
			StarterCode: map[string]string{
				"python":     "def maxSubArray(nums):\n    # Write your code here\n    pass",
				"javascript": "function maxSubArray(nums) {\n    // Write your code here\n}",
				"go":         "package main\n\nfunc maxSubArray(nums []int) int {\n    return 0\n}",
				"cpp":        "#include <vector>\n\nclass Solution {\npublic:\n    int maxSubArray(std::vector<int>& nums) {\n        return 0;\n    }\n};",
				"java":       "public class Solution {\n    public int maxSubArray(int[] nums) {\n        return 0;\n    }\n}",
			},
			Editorial: "<p>Use Kadane's Algorithm: track max sum ending at current element vs absolute max sum.</p>",
			TestCases: []SeedTestCase{
				{Input: "-2 1 -3 4 -1 2 1 -5 4", Expected: "6", IsHidden: false},
				{Input: "1", Expected: "1", IsHidden: false},
				{Input: "5 4 -1 7 8", Expected: "23", IsHidden: true},
			},
		},
		{
			Title:       "Climbing Stairs",
			Slug:        "climbing-stairs",
			Description: "<p>You are climbing a staircase. It takes <code>n</code> steps to reach the top. Each time you can either climb <code>1</code> or <code>2</code> steps. In how many distinct ways can you climb to the top?</p>",
			Difficulty:  "easy",
			Tags:        []string{"dynamic-programming"},
			Constraints: "<p><code>1 <= n <= 45</code></p>",
			StarterCode: map[string]string{
				"python":     "def climbStairs(n):\n    # Write your code here\n    pass",
				"javascript": "function climbStairs(n) {\n    // Write your code here\n}",
				"go":         "package main\n\nfunc climbStairs(n int) int {\n    return 0\n}",
				"cpp":        "class Solution {\npublic:\n    int climbStairs(int n) {\n        return 0;\n    }\n};",
				"java":       "public class Solution {\n    public int climbStairs(int n) {\n        return 0;\n    }\n}",
			},
			Editorial: "<p>This is equivalent to the Fibonacci sequence: f(n) = f(n-1) + f(n-2) with f(1)=1, f(2)=2.</p>",
			TestCases: []SeedTestCase{
				{Input: "2", Expected: "2", IsHidden: false},
				{Input: "3", Expected: "3", IsHidden: false},
				{Input: "4", Expected: "5", IsHidden: true},
			},
		},
		{
			Title:       "Container With Most Water",
			Slug:        "container-with-most-water",
			Description: "<p>You are given an integer array <code>height</code> of length <code>n</code>. Find two lines that together with the x-axis form a container, such that the container contains the most water.</p>",
			Difficulty:  "medium",
			Tags:        []string{"arrays", "two-pointers"},
			Constraints: "<p><code>n == height.length</code> and <code>2 <= n <= 10<sup>5</sup></code></p>",
			StarterCode: map[string]string{
				"python":     "def maxArea(height):\n    # Write your code here\n    pass",
				"javascript": "function maxArea(height) {\n    // Write your code here\n}",
				"go":         "package main\n\nfunc maxArea(height []int) int {\n    return 0\n}",
				"cpp":        "#include <vector>\n\nclass Solution {\npublic:\n    int maxArea(std::vector<int>& height) {\n        return 0;\n    }\n};",
				"java":       "public class Solution {\n    public int maxArea(int[] height) {\n        return 0;\n    }\n}",
			},
			Editorial: "<p>Use a two-pointer approach starting from both ends. Move the pointer pointing to the shorter line inwards at each step.</p>",
			TestCases: []SeedTestCase{
				{Input: "1 8 6 2 5 4 8 3 7", Expected: "49", IsHidden: false},
				{Input: "1 1", Expected: "1", IsHidden: false},
				{Input: "4 3 2 1 4", Expected: "16", IsHidden: true},
			},
		},
		{
			Title:       "Coin Change",
			Slug:        "coin-change",
			Description: "<p>You are given an integer array <code>coins</code> representing coins of different denominations and an integer <code>amount</code> representing a total amount of money. Return <i>the fewest number of coins that you need to make up that amount</i>.</p>",
			Difficulty:  "medium",
			Tags:        []string{"dynamic-programming"},
			Constraints: "<p><code>1 <= coins.length <= 12</code></p><p><code>0 <= amount <= 10<sup>4</sup></code></p>",
			StarterCode: map[string]string{
				"python":     "def coinChange(coins, amount):\n    # Write your code here\n    pass",
				"javascript": "function coinChange(coins, amount) {\n    // Write your code here\n}",
				"go":         "package main\n\nfunc coinChange(coins []int, amount int) int {\n    return -1\n}",
				"cpp":        "#include <vector>\n\nclass Solution {\npublic:\n    int coinChange(std::vector<int>& coins, int amount) {\n        return -1;\n    }\n};",
				"java":       "public class Solution {\n    public int coinChange(int[] coins, int amount) {\n        return -1;\n    }\n}",
			},
			Editorial: "<p>Standard 1D Dynamic Programming. Initialize an array of size amount + 1 with a high default value. For each amount, check combinations with each coin.</p>",
			TestCases: []SeedTestCase{
				{Input: "1 2 5\n11", Expected: "3", IsHidden: false},
				{Input: "2\n3", Expected: "-1", IsHidden: false},
				{Input: "1\n0", Expected: "0", IsHidden: true},
			},
		},
		{
			Title:       "Longest Substring Without Repeating Characters",
			Slug:        "longest-substring-without-repeating-characters",
			Description: "<p>Given a string <code>s</code>, find the length of the <b>longest substring</b> without repeating characters.</p>",
			Difficulty:  "medium",
			Tags:        []string{"strings", "sliding-window"},
			Constraints: "<p><code>0 <= s.length <= 5 * 10<sup>4</sup></code></p>",
			StarterCode: map[string]string{
				"python":     "def lengthOfLongestSubstring(s):\n    # Write your code here\n    pass",
				"javascript": "function lengthOfLongestSubstring(s) {\n    // Write your code here\n}",
				"go":         "package main\n\nfunc lengthOfLongestSubstring(s string) int {\n    return 0\n}",
				"cpp":        "#include <string>\n\nclass Solution {\npublic:\n    int lengthOfLongestSubstring(std::string s) {\n        return 0;\n    }\n};",
				"java":       "public class Solution {\n    public int lengthOfLongestSubstring(String s) {\n        return 0;\n    }\n}",
			},
			Editorial: "<p>Sliding window with left and right pointers. Track indices of characters in a hash map to skip quickly when duplicates are found.</p>",
			TestCases: []SeedTestCase{
				{Input: "abcabcbb", Expected: "3", IsHidden: false},
				{Input: "bbbbb", Expected: "1", IsHidden: false},
				{Input: "pwwkew", Expected: "3", IsHidden: true},
			},
		},
	}
}

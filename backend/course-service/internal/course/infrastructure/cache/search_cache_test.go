package cache

import (
	"fmt"
	"sync"
	"testing"
)

// ============================================================================
// Test fixture: seed data from 999_seed_data.sql
// ============================================================================

func seedSubjects() []SearchSubject {
	return []SearchSubject{
		// Languages
		{SubjectID: "LA1003", SubjectTitle: "English 1", SubjectCredit: 2},
		{SubjectID: "LA1005", SubjectTitle: "English 2", SubjectCredit: 2},
		{SubjectID: "LA1007", SubjectTitle: "English 3", SubjectCredit: 2},
		{SubjectID: "LA1009", SubjectTitle: "English 4", SubjectCredit: 2},

		// Mathematics
		{SubjectID: "MT1003", SubjectTitle: "Calculus 1", SubjectCredit: 4},
		{SubjectID: "MT1005", SubjectTitle: "Calculus 2", SubjectCredit: 4},
		{SubjectID: "MT1007", SubjectTitle: "Linear Algebra", SubjectCredit: 3},
		{SubjectID: "MT2013", SubjectTitle: "Probability and Statistics", SubjectCredit: 4},

		// Physics & Chemistry
		{SubjectID: "PH1003", SubjectTitle: "General Physics 1", SubjectCredit: 4},
		{SubjectID: "PH1007", SubjectTitle: "General Physics Labs", SubjectCredit: 1},
		{SubjectID: "CH1003", SubjectTitle: "General Chemistry", SubjectCredit: 3},

		// Core Computing
		{SubjectID: "CO1005", SubjectTitle: "Introduction to Computing", SubjectCredit: 4},
		{SubjectID: "CO1023", SubjectTitle: "Digital Systems", SubjectCredit: 3},
		{SubjectID: "CO1007", SubjectTitle: "Discrete Structures for Computing", SubjectCredit: 4},
		{SubjectID: "CO1027", SubjectTitle: "Programming Fundamentals", SubjectCredit: 3},
		{SubjectID: "CO2003", SubjectTitle: "Data Structures and Algorithms", SubjectCredit: 4},
		{SubjectID: "CO2007", SubjectTitle: "Computer Architecture", SubjectCredit: 4},
		{SubjectID: "CO2011", SubjectTitle: "Mathematical Modeling", SubjectCredit: 3},
		{SubjectID: "CO2017", SubjectTitle: "Operating Systems", SubjectCredit: 3},
		{SubjectID: "CO2039", SubjectTitle: "Advanced Programming", SubjectCredit: 3},
		{SubjectID: "CO2013", SubjectTitle: "Software Engineering", SubjectCredit: 4},
		{SubjectID: "CO2001", SubjectTitle: "Programming Integration Project", SubjectCredit: 3},
		{SubjectID: "CO3001", SubjectTitle: "Database Systems", SubjectCredit: 4},
		{SubjectID: "CO3005", SubjectTitle: "Principles of Programming Languages", SubjectCredit: 4},
		{SubjectID: "CO3093", SubjectTitle: "Computer Networks", SubjectCredit: 4},
		{SubjectID: "CO3335", SubjectTitle: "Internship", SubjectCredit: 3},
		{SubjectID: "CO4029", SubjectTitle: "Specialized Project", SubjectCredit: 3},
		{SubjectID: "CO4337", SubjectTitle: "Capstone Project (Computer Science)", SubjectCredit: 6},

		// Political/Ideology
		{SubjectID: "SP1031", SubjectTitle: "Marxist - Leninist Philosophy", SubjectCredit: 3},
		{SubjectID: "SP1033", SubjectTitle: "Marxist - Leninist Political Economy", SubjectCredit: 2},
		{SubjectID: "SP1035", SubjectTitle: "Scientific Socialism", SubjectCredit: 2},
		{SubjectID: "SP1039", SubjectTitle: "History of Vietnamese Communist Party", SubjectCredit: 2},
		{SubjectID: "SP1037", SubjectTitle: "Ho Chi Minh Ideology", SubjectCredit: 2},
		{SubjectID: "SP1007", SubjectTitle: "Professional Skills for Engineers", SubjectCredit: 2},

		// Military & PE
		{SubjectID: "MI1003", SubjectTitle: "Military Training", SubjectCredit: 0},
		{SubjectID: "CO4031", SubjectTitle: "Physical Education", SubjectCredit: 3},

		// Electives
		{SubjectID: "CO3033", SubjectTitle: "Software Project Management", SubjectCredit: 3},
		{SubjectID: "CO3035", SubjectTitle: "Compiler Construction", SubjectCredit: 3},
		{SubjectID: "CO3037", SubjectTitle: "Software Testing", SubjectCredit: 3},
		{SubjectID: "CO3041", SubjectTitle: "Software Architecture", SubjectCredit: 3},
		{SubjectID: "CO3043", SubjectTitle: "Advanced Software Engineering", SubjectCredit: 3},
		{SubjectID: "CO3045", SubjectTitle: "Selected Topics in High Performance Computing", SubjectCredit: 3},
		{SubjectID: "CO3047", SubjectTitle: "Mobile Application Development", SubjectCredit: 3},
		{SubjectID: "CO3049", SubjectTitle: "Game Programming", SubjectCredit: 3},
		{SubjectID: "CO3051", SubjectTitle: "Web Programming", SubjectCredit: 3},
		{SubjectID: "CO3057", SubjectTitle: "Advanced Computer Networks", SubjectCredit: 3},
		{SubjectID: "CO3059", SubjectTitle: "Cryptography and Network Security", SubjectCredit: 3},
		{SubjectID: "CO3061", SubjectTitle: "Distributed Systems", SubjectCredit: 3},
		{SubjectID: "CO3065", SubjectTitle: "Advance Cryptography and Coding Theory", SubjectCredit: 3},
		{SubjectID: "CO3067", SubjectTitle: "Information and Social Networks", SubjectCredit: 3},
		{SubjectID: "CO3069", SubjectTitle: "Data Warehouses and Decision Support Systems", SubjectCredit: 3},
		{SubjectID: "CO3071", SubjectTitle: "Big Data Analytics and Business Intelligence", SubjectCredit: 3},
		{SubjectID: "CO3083", SubjectTitle: "Enterprise Resource Planning Systems", SubjectCredit: 3},
		{SubjectID: "CO3085", SubjectTitle: "Management Information Systems", SubjectCredit: 3},
		{SubjectID: "CO3089", SubjectTitle: "Biometric Security", SubjectCredit: 3},
		{SubjectID: "CO3011", SubjectTitle: "Distributed and Object-Oriented Databases", SubjectCredit: 3},
		{SubjectID: "CO3013", SubjectTitle: "Electronic Commerce", SubjectCredit: 3},
		{SubjectID: "CO3015", SubjectTitle: "Data Warehouses and Decision Support Systems", SubjectCredit: 3},
		{SubjectID: "CO3017", SubjectTitle: "Information System Security", SubjectCredit: 3},
		{SubjectID: "CO3021", SubjectTitle: "Systems Analysis and Design", SubjectCredit: 3},
		{SubjectID: "CO3023", SubjectTitle: "Big Data Analytics and Business Intelligence", SubjectCredit: 3},
		{SubjectID: "CO3027", SubjectTitle: "Enterprise Resource Planning Systems", SubjectCredit: 3},
		{SubjectID: "CO3029", SubjectTitle: "Management Information Systems", SubjectCredit: 3},
		{SubjectID: "CO3031", SubjectTitle: "Biometric Security", SubjectCredit: 3},
	}
}

// newLoadedCache is a test helper that creates and loads a cache.
func newLoadedCache() *SearchSubjectCache {
	c := NewSearchSubjectCache()
	c.LoadData(seedSubjects())
	return c
}

// ============================================================================
// Tests: NewSearchSubjectCache / IsReady / LoadData
// ============================================================================

func TestNewSearchSubjectCache_NotReady(t *testing.T) {
	c := NewSearchSubjectCache()
	if c.IsReady() {
		t.Fatal("expected IsReady()=false before LoadData")
	}
}

func TestLoadData_MakesCacheReady(t *testing.T) {
	c := newLoadedCache()
	if !c.IsReady() {
		t.Fatal("expected IsReady()=true after LoadData")
	}
}

func TestLoadData_EmptySlice(t *testing.T) {
	c := NewSearchSubjectCache()
	c.LoadData([]SearchSubject{})
	if c.IsReady() {
		t.Fatal("expected IsReady()=false for empty data")
	}
}

// ============================================================================
// Tests: Exact ID match
// ============================================================================

func TestSearch_ExactID(t *testing.T) {
	c := newLoadedCache()

	tests := []struct {
		keyword    string
		wantID     string
		wantTitle  string
		wantCredit int
	}{
		{"CO2003", "CO2003", "Data Structures and Algorithms", 4},
		{"MT1003", "MT1003", "Calculus 1", 4},
		{"LA1003", "LA1003", "English 1", 2},
		{"SP1031", "SP1031", "Marxist - Leninist Philosophy", 3},
		{"CO4337", "CO4337", "Capstone Project (Computer Science)", 6},
	}

	for _, tc := range tests {
		t.Run(tc.keyword, func(t *testing.T) {
			results := c.Search(tc.keyword, 20)
			if len(results) != 1 {
				t.Fatalf("Search(%q): got %d results, want 1", tc.keyword, len(results))
			}
			r := results[0]
			if r.SubjectID != tc.wantID {
				t.Errorf("SubjectID = %q, want %q", r.SubjectID, tc.wantID)
			}
			if r.SubjectTitle != tc.wantTitle {
				t.Errorf("SubjectTitle = %q, want %q", r.SubjectTitle, tc.wantTitle)
			}
			if r.SubjectCredit != tc.wantCredit {
				t.Errorf("SubjectCredit = %d, want %d", r.SubjectCredit, tc.wantCredit)
			}
		})
	}
}

func TestSearch_ExactID_CaseInsensitive(t *testing.T) {
	c := newLoadedCache()

	results := c.Search("co2003", 20)
	if len(results) != 1 {
		t.Fatalf("Search(co2003): got %d results, want 1", len(results))
	}
	if results[0].SubjectID != "CO2003" {
		t.Errorf("SubjectID = %q, want CO2003", results[0].SubjectID)
	}
}

// ============================================================================
// Tests: Search by partial subject ID
// ============================================================================

func TestSearch_PartialID_Prefix(t *testing.T) {
	c := newLoadedCache()

	// "CO30" should match many CO30xx subjects
	results := c.Search("CO30", 50)
	if len(results) == 0 {
		t.Fatal("Search(CO30): expected results, got 0")
	}
	for _, r := range results {
		if r.SubjectID[:4] != "CO30" && r.SubjectID[:4] != "co30" {
			// The search matches against normalized IDs, so any CO30xx should match
			t.Errorf("unexpected result: %s (%s)", r.SubjectID, r.SubjectTitle)
		}
	}
}

func TestSearch_PartialID_LA(t *testing.T) {
	c := newLoadedCache()

	results := c.Search("LA10", 20)
	if len(results) != 4 {
		t.Fatalf("Search(LA10): got %d results, want 4 (LA1003, LA1005, LA1007, LA1009)", len(results))
	}
	ids := map[string]bool{}
	for _, r := range results {
		ids[r.SubjectID] = true
	}
	for _, want := range []string{"LA1003", "LA1005", "LA1007", "LA1009"} {
		if !ids[want] {
			t.Errorf("missing %s in results", want)
		}
	}
}

func TestSearch_PartialID_MT_2Chars(t *testing.T) {
	c := newLoadedCache()

	// "MT" (2 chars) uses linear scan fallback → matches all MT subjects
	results := c.Search("MT", 20)
	if len(results) < 4 {
		t.Fatalf("Search(MT): got %d results, want >=4 (MT1003, MT1005, MT1007, MT2013)", len(results))
	}
	ids := map[string]bool{}
	for _, r := range results {
		ids[r.SubjectID] = true
	}
	for _, want := range []string{"MT1003", "MT1005", "MT1007", "MT2013"} {
		if !ids[want] {
			t.Errorf("missing %s in MT results", want)
		}
	}
}

func TestSearch_PartialID_MT_3Chars(t *testing.T) {
	c := newLoadedCache()

	// "MT1" (3 chars) uses trigram index
	results := c.Search("MT1", 20)
	if len(results) < 3 {
		t.Fatalf("Search(MT1): got %d results, want >=3", len(results))
	}
	for _, r := range results {
		if r.SubjectID[:3] != "MT1" {
			t.Errorf("unexpected result: %s", r.SubjectID)
		}
	}
}

// ============================================================================
// Tests: Search by title keyword
// ============================================================================

func TestSearch_TitleKeyword_Software(t *testing.T) {
	c := newLoadedCache()

	results := c.Search("Software", 20)
	if len(results) == 0 {
		t.Fatal("Search(Software): expected results")
	}
	// Should find: Software Engineering, Software Project Management,
	// Software Testing, Software Architecture, Advanced Software Engineering
	found := map[string]bool{}
	for _, r := range results {
		found[r.SubjectID] = true
	}
	expected := []string{"CO2013", "CO3033", "CO3037", "CO3041", "CO3043"}
	for _, id := range expected {
		if !found[id] {
			t.Errorf("missing %s in software search results", id)
		}
	}
}

func TestSearch_TitleKeyword_Computing(t *testing.T) {
	c := newLoadedCache()

	results := c.Search("Computing", 20)
	if len(results) == 0 {
		t.Fatal("Search(Computing): expected results")
	}
	found := map[string]bool{}
	for _, r := range results {
		found[r.SubjectID] = true
	}
	// "Introduction to Computing", "Discrete Structures for Computing",
	// "Selected Topics in High Performance Computing"
	for _, id := range []string{"CO1005", "CO1007", "CO3045"} {
		if !found[id] {
			t.Errorf("missing %s in Computing results", id)
		}
	}
}

func TestSearch_TitleKeyword_CaseInsensitive(t *testing.T) {
	c := newLoadedCache()

	lower := c.Search("software", 20)
	upper := c.Search("SOFTWARE", 20)
	mixed := c.Search("SoFtWaRe", 20)

	if len(lower) != len(upper) || len(lower) != len(mixed) {
		t.Fatalf("case sensitivity mismatch: lower=%d upper=%d mixed=%d",
			len(lower), len(upper), len(mixed))
	}
}

func TestSearch_TitleKeyword_English(t *testing.T) {
	c := newLoadedCache()

	results := c.Search("English", 20)
	if len(results) < 4 {
		t.Fatalf("Search(English): got %d results, want >=4", len(results))
	}
}

func TestSearch_TitleKeyword_Data(t *testing.T) {
	c := newLoadedCache()

	results := c.Search("Data", 20)
	if len(results) == 0 {
		t.Fatal("Search(Data): expected results")
	}
	// Should include: Data Structures and Algorithms, Database Systems,
	// Data Warehouses..., Big Data Analytics...
	found := map[string]bool{}
	for _, r := range results {
		found[r.SubjectID] = true
	}
	if !found["CO2003"] {
		t.Error("missing CO2003 (Data Structures and Algorithms)")
	}
	if !found["CO3001"] {
		t.Error("missing CO3001 (Database Systems)")
	}
}

func TestSearch_TitleKeyword_Programming(t *testing.T) {
	c := newLoadedCache()

	results := c.Search("Programming", 20)
	found := map[string]bool{}
	for _, r := range results {
		found[r.SubjectID] = true
	}
	// Programming Fundamentals, Advanced Programming, Programming Integration Project,
	// Principles of Programming Languages, Game Programming, Web Programming
	expected := []string{"CO1027", "CO2039", "CO2001", "CO3005", "CO3049", "CO3051"}
	for _, id := range expected {
		if !found[id] {
			t.Errorf("missing %s in Programming results", id)
		}
	}
}

// ============================================================================
// Tests: Search by combined / multi-word queries
// ============================================================================

func TestSearch_MultiWord_ComputerNetworks(t *testing.T) {
	c := newLoadedCache()

	results := c.Search("Computer Networks", 20)
	if len(results) == 0 {
		t.Fatal("Search(Computer Networks): expected results")
	}
	found := map[string]bool{}
	for _, r := range results {
		found[r.SubjectID] = true
	}
	if !found["CO3093"] {
		t.Error("missing CO3093 (Computer Networks)")
	}
}

func TestSearch_MultiWord_BigData(t *testing.T) {
	c := newLoadedCache()

	results := c.Search("Big Data", 20)
	found := map[string]bool{}
	for _, r := range results {
		found[r.SubjectID] = true
	}
	// CO3071, CO3023: "Big Data Analytics and Business Intelligence"
	if !found["CO3071"] && !found["CO3023"] {
		t.Error("expected at least one Big Data subject")
	}
}

// ============================================================================
// Tests: No results
// ============================================================================

func TestSearch_NoResults(t *testing.T) {
	c := newLoadedCache()

	tests := []string{
		"ZZZZZZ",
		"XY9999",
		"NonExistent Course Name",
		"Quantum Teleportation",
	}
	for _, kw := range tests {
		results := c.Search(kw, 20)
		if len(results) != 0 {
			t.Errorf("Search(%q): got %d results, want 0", kw, len(results))
		}
	}
}

func TestSearch_EmptyKeyword(t *testing.T) {
	c := newLoadedCache()
	results := c.Search("", 20)
	if results != nil {
		t.Errorf("Search(''): expected nil, got %d results", len(results))
	}
}

func TestSearch_WhitespaceOnlyKeyword(t *testing.T) {
	c := newLoadedCache()
	results := c.Search("   ", 20)
	if results != nil {
		t.Errorf("Search('   '): expected nil, got %d results", len(results))
	}
}

// ============================================================================
// Tests: Limit
// ============================================================================

func TestSearch_LimitRespected(t *testing.T) {
	c := newLoadedCache()

	// "CO" (2 chars, linear scan) matches many subjects; check limit is honoured
	results := c.Search("CO", 5)
	if len(results) != 5 {
		t.Errorf("Search(CO, limit=5): got %d results, want 5", len(results))
	}
}

func TestSearch_DefaultLimit(t *testing.T) {
	c := newLoadedCache()
	// limit <= 0 defaults to 20
	results := c.Search("CO", 0)
	if len(results) != 20 {
		t.Errorf("Search(CO, limit=0): got %d results, want 20 (default limit)", len(results))
	}
}

func TestSearch_LimitOne_ShortKeyword(t *testing.T) {
	c := newLoadedCache()
	// 2-char keyword linear scan with limit=1
	results := c.Search("CO", 1)
	if len(results) != 1 {
		t.Errorf("Search(CO, limit=1): got %d results, want 1", len(results))
	}
}

func TestSearch_LimitOne_LongKeyword(t *testing.T) {
	c := newLoadedCache()
	// 3+ char keyword trigram path with limit=1
	results := c.Search("Software", 1)
	if len(results) != 1 {
		t.Errorf("Search(Software, limit=1): got %d results, want 1", len(results))
	}
}

// ============================================================================
// Tests: removeAccents (internal helper)
// ============================================================================

func TestRemoveAccents(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"Hello World", "hello world"},
		{"HELLO", "hello"},
		{"Đại số tuyến tính", "dai so tuyen tinh"},
		{"Xác suất thống kê", "xac suat thong ke"},
		{"Cấu trúc dữ liệu", "cau truc du lieu"},
		{"Hồ Chí Minh", "ho chi minh"},
		{"", ""},
		{"   multiple   spaces   ", "multiple spaces"},
		{"CO2003", "co2003"},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			got := removeAccents(tc.input)
			if got != tc.want {
				t.Errorf("removeAccents(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

// ============================================================================
// Tests: extractTrigrams
// ============================================================================

func TestExtractTrigrams(t *testing.T) {
	tests := []struct {
		input string
		want  int // expected number of trigrams
	}{
		{"ab", 1},       // shorter than ngramSize → return as-is
		{"abc", 1},      // exactly one trigram
		{"abcd", 2},     // "abc", "bcd"
		{"calculus", 6}, // len=8 → 8-3+1 = 6
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			grams := extractTrigrams(tc.input)
			if len(grams) != tc.want {
				t.Errorf("extractTrigrams(%q) produced %d grams, want %d", tc.input, len(grams), tc.want)
			}
		})
	}
}

// ============================================================================
// Tests: Data integrity — search results preserve original fields
// ============================================================================

func TestSearch_PreservesOriginalFields(t *testing.T) {
	c := newLoadedCache()

	results := c.Search("CO4337", 1)
	if len(results) != 1 {
		t.Fatal("expected 1 result for CO4337")
	}
	r := results[0]
	// Must return the ORIGINAL (non-normalized) values
	if r.SubjectID != "CO4337" {
		t.Errorf("SubjectID = %q, want CO4337", r.SubjectID)
	}
	if r.SubjectTitle != "Capstone Project (Computer Science)" {
		t.Errorf("SubjectTitle = %q, want 'Capstone Project (Computer Science)'", r.SubjectTitle)
	}
	if r.SubjectCredit != 6 {
		t.Errorf("SubjectCredit = %d, want 6", r.SubjectCredit)
	}
}

// ============================================================================
// Tests: Concurrent safety
// ============================================================================

func TestSearch_ConcurrentSafe(t *testing.T) {
	c := newLoadedCache()

	keywords := []string{"CO", "Software", "MT1003", "English", "Data", "SP", "Programming", "calculus"}
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			kw := keywords[idx%len(keywords)]
			results := c.Search(kw, 10)
			// Just ensure no panic / data race
			_ = results
		}(i)
	}
	wg.Wait()
}

func TestLoadData_ConcurrentWithSearch(t *testing.T) {
	c := newLoadedCache()

	var wg sync.WaitGroup
	// Concurrent searches
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = c.Search("Software", 10)
		}()
	}
	// Concurrent reload
	wg.Add(1)
	go func() {
		defer wg.Done()
		c.LoadData(seedSubjects())
	}()
	wg.Wait()
}

// ============================================================================
// Tests: Specific edge cases from seed data
// ============================================================================

func TestSearch_SpecialCharInTitle(t *testing.T) {
	c := newLoadedCache()

	// "Capstone Project (Computer Science)" contains parentheses
	results := c.Search("Computer Science", 10)
	found := false
	for _, r := range results {
		if r.SubjectID == "CO4337" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Search('Computer Science') should find CO4337")
	}
}

func TestSearch_Marxist(t *testing.T) {
	c := newLoadedCache()

	results := c.Search("Marxist", 10)
	if len(results) != 2 {
		t.Fatalf("Search(Marxist): got %d results, want 2 (SP1031, SP1033)", len(results))
	}
	found := map[string]bool{}
	for _, r := range results {
		found[r.SubjectID] = true
	}
	if !found["SP1031"] || !found["SP1033"] {
		t.Error("expected SP1031 and SP1033")
	}
}

func TestSearch_Security(t *testing.T) {
	c := newLoadedCache()

	results := c.Search("Security", 20)
	found := map[string]bool{}
	for _, r := range results {
		found[r.SubjectID] = true
	}
	// Cryptography and Network Security, Biometric Security (x2), Information System Security
	expected := []string{"CO3059", "CO3089", "CO3017", "CO3031"}
	for _, id := range expected {
		if !found[id] {
			t.Errorf("missing %s in Security results", id)
		}
	}
}

func TestSearch_ShortKeyword_2Chars(t *testing.T) {
	c := newLoadedCache()

	// 2-char keyword → linear scan fallback
	results := c.Search("PH", 20)
	if len(results) < 2 {
		t.Fatalf("Search(PH): got %d results, want >=2 (PH1003, PH1007)", len(results))
	}
	ids := map[string]bool{}
	for _, r := range results {
		ids[r.SubjectID] = true
	}
	if !ids["PH1003"] || !ids["PH1007"] {
		t.Error("expected PH1003 and PH1007 in results")
	}
}

func TestSearch_ShortKeyword_2Chars_SP(t *testing.T) {
	c := newLoadedCache()

	// "SP" matches all political subjects
	results := c.Search("SP", 20)
	if len(results) < 6 {
		t.Fatalf("Search(SP): got %d results, want >=6", len(results))
	}
	ids := map[string]bool{}
	for _, r := range results {
		ids[r.SubjectID] = true
	}
	for _, want := range []string{"SP1031", "SP1033", "SP1035", "SP1037", "SP1039", "SP1007"} {
		if !ids[want] {
			t.Errorf("missing %s in SP results", want)
		}
	}
}

func TestSearch_ShortKeyword_2Chars_LA(t *testing.T) {
	c := newLoadedCache()

	// "LA" matches LA subjects by ID AND titles containing "la" (e.g. "Linear Algebra", "Languages")
	results := c.Search("LA", 20)
	if len(results) < 4 {
		t.Fatalf("Search(LA): got %d results, want >=4", len(results))
	}
	// At minimum, all 4 LA subjects must be present
	ids := map[string]bool{}
	for _, r := range results {
		ids[r.SubjectID] = true
	}
	for _, want := range []string{"LA1003", "LA1005", "LA1007", "LA1009"} {
		if !ids[want] {
			t.Errorf("missing %s in LA results", want)
		}
	}
}

func TestSearch_SingleChar(t *testing.T) {
	c := newLoadedCache()

	// Single char "1" appears in almost every subject ID
	results := c.Search("1", 10)
	if len(results) != 10 {
		t.Errorf("Search(1, limit=10): got %d results, want 10", len(results))
	}
}

func TestSearch_SingleChar_NoMatch(t *testing.T) {
	c := newLoadedCache()

	// Single char that appears nowhere in IDs or titles (normalized)
	results := c.Search("Q", 20)
	if len(results) != 0 {
		t.Errorf("Search(Q): got %d results, want 0", len(results))
	}
}

func TestSearch_TwoChars_InTitle(t *testing.T) {
	c := newLoadedCache()

	// "Ho" appears in title "Ho Chi Minh Ideology" (normalized: "ho chi minh ideology")
	results := c.Search("Ho", 20)
	found := false
	for _, r := range results {
		if r.SubjectID == "SP1037" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Search(Ho): expected SP1037 (Ho Chi Minh Ideology) in results")
	}
}

// ============================================================================
// Benchmarks
// ============================================================================

func BenchmarkSearch_ExactID(b *testing.B) {
	c := newLoadedCache()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Search("CO2003", 20)
	}
}

func BenchmarkSearch_PartialID(b *testing.B) {
	c := newLoadedCache()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Search("CO30", 20)
	}
}

func BenchmarkSearch_TitleKeyword(b *testing.B) {
	c := newLoadedCache()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Search("Software", 20)
	}
}

func BenchmarkSearch_MultiWord(b *testing.B) {
	c := newLoadedCache()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Search("Computer Networks", 20)
	}
}

func BenchmarkSearch_NoHit(b *testing.B) {
	c := newLoadedCache()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Search("ZZZZZZ", 20)
	}
}

func BenchmarkSearch_Parallel(b *testing.B) {
	c := newLoadedCache()
	keywords := []string{"CO", "Software", "MT1003", "English", "Data", "SP"}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			c.Search(keywords[i%len(keywords)], 20)
			i++
		}
	})
}

func BenchmarkLoadData(b *testing.B) {
	data := seedSubjects()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c := NewSearchSubjectCache()
		c.LoadData(data)
	}
}

func BenchmarkRemoveAccents(b *testing.B) {
	inputs := []string{
		"Đại số tuyến tính",
		"Cấu trúc dữ liệu và giải thuật",
		"Software Engineering",
		"CO2003",
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		removeAccents(inputs[i%len(inputs)])
	}
}

func BenchmarkExtractTrigrams(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		extractTrigrams("software engineering")
	}
}

// ============================================================================
// Table-driven comprehensive test
// ============================================================================

func TestSearch_TableDriven(t *testing.T) {
	c := newLoadedCache()

	tests := []struct {
		keyword    string
		limit      int
		minResults int            // at least this many results
		mustHave   []string       // these SubjectIDs must be in results
		mustNotHave []string      // these SubjectIDs must NOT be in results
	}{
		{
			keyword: "Calculus", limit: 20, minResults: 2,
			mustHave: []string{"MT1003", "MT1005"},
		},
		{
			keyword: "General", limit: 20, minResults: 3,
			mustHave: []string{"PH1003", "PH1007", "CH1003"},
		},
		{
			keyword: "Distributed", limit: 20, minResults: 2,
			mustHave: []string{"CO3061", "CO3011"},
		},
		{
			keyword: "Internship", limit: 20, minResults: 1,
			mustHave: []string{"CO3335"},
		},
		{
			keyword: "Military", limit: 20, minResults: 1,
			mustHave:    []string{"MI1003"},
			mustNotHave: []string{"CO1005"},
		},
		{
			keyword: "Cryptography", limit: 20, minResults: 2,
			mustHave: []string{"CO3059", "CO3065"},
		},
		{
			keyword: "CO1", limit: 20, minResults: 3,
			mustHave: []string{"CO1005", "CO1023", "CO1007", "CO1027"},
		},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprintf("keyword=%s", tc.keyword), func(t *testing.T) {
			results := c.Search(tc.keyword, tc.limit)
			if len(results) < tc.minResults {
				t.Fatalf("got %d results, want >= %d", len(results), tc.minResults)
			}

			found := map[string]bool{}
			for _, r := range results {
				found[r.SubjectID] = true
			}

			for _, id := range tc.mustHave {
				if !found[id] {
					t.Errorf("missing expected SubjectID %s", id)
				}
			}
			for _, id := range tc.mustNotHave {
				if found[id] {
					t.Errorf("unexpected SubjectID %s in results", id)
				}
			}
		})
	}
}

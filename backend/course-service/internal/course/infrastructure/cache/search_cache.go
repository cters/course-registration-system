package cache

import (
	"strings"
	"sync"
)

type SearchSubject struct {
	SubjectID   string `json:"subject_id"`
	SubjectTitle 	 string `json:"subject_title"`
	SubjectCredit 	 int    `json:"subject_credit"`

	searchID string
	searchTitle string
}

type SearchSubjectCache struct {
	mu           sync.RWMutex
	subjects     []SearchSubject
	idIndex      map[string]int
	trigramIndex map[string]BitSet
}

func NewSearchSubjectCache() *SearchSubjectCache {
	return &SearchSubjectCache{}
}

// IsReady trả về true khi dữ liệu đã được nạp vào bộ nhớ.
func (c *SearchSubjectCache) IsReady() bool {
	c.mu.RLock()
	ready := len(c.subjects) > 0
	c.mu.RUnlock()
	return ready
} 

const ngramSize = 3

var viMap = map[rune]rune{
	'à': 'a', 'á': 'a', 'ạ': 'a', 'ả': 'a', 'ã': 'a',
	'â': 'a', 'ầ': 'a', 'ấ': 'a', 'ậ': 'a', 'ẩ': 'a', 'ẫ': 'a',
	'ă': 'a', 'ằ': 'a', 'ắ': 'a', 'ặ': 'a', 'ẳ': 'a', 'ẵ': 'a',

	'è': 'e', 'é': 'e', 'ẹ': 'e', 'ẻ': 'e', 'ẽ': 'e',
	'ê': 'e', 'ề': 'e', 'ế': 'e', 'ệ': 'e', 'ể': 'e', 'ễ': 'e',

	'ì': 'i', 'í': 'i', 'ị': 'i', 'ỉ': 'i', 'ĩ': 'i',

	'ò': 'o', 'ó': 'o', 'ọ': 'o', 'ỏ': 'o', 'õ': 'o',
	'ô': 'o', 'ồ': 'o', 'ố': 'o', 'ộ': 'o', 'ổ': 'o', 'ỗ': 'o',
	'ơ': 'o', 'ờ': 'o', 'ớ': 'o', 'ợ': 'o', 'ở': 'o', 'ỡ': 'o',

	'ù': 'u', 'ú': 'u', 'ụ': 'u', 'ủ': 'u', 'ũ': 'u',
	'ư': 'u', 'ừ': 'u', 'ứ': 'u', 'ự': 'u', 'ử': 'u', 'ữ': 'u',

	'ỳ': 'y', 'ý': 'y', 'ỵ': 'y', 'ỷ': 'y', 'ỹ': 'y',

	'đ': 'd',

	// HOA
	'À': 'a', 'Á': 'a', 'Ạ': 'a', 'Ả': 'a', 'Ã': 'a',
	'Â': 'a', 'Ầ': 'a', 'Ấ': 'a', 'Ậ': 'a', 'Ẩ': 'a', 'Ẫ': 'a',
	'Ă': 'a', 'Ằ': 'a', 'Ắ': 'a', 'Ặ': 'a', 'Ẳ': 'a', 'Ẵ': 'a',

	'È': 'e', 'É': 'e', 'Ẹ': 'e', 'Ẻ': 'e', 'Ẽ': 'e',
	'Ê': 'e', 'Ề': 'e', 'Ế': 'e', 'Ệ': 'e', 'Ể': 'e', 'Ễ': 'e',

	'Ì': 'i', 'Í': 'i', 'Ị': 'i', 'Ỉ': 'i', 'Ĩ': 'i',

	'Ò': 'o', 'Ó': 'o', 'Ọ': 'o', 'Ỏ': 'o', 'Õ': 'o',
	'Ô': 'o', 'Ồ': 'o', 'Ố': 'o', 'Ộ': 'o', 'Ổ': 'o', 'Ỗ': 'o',
	'Ơ': 'o', 'Ờ': 'o', 'Ớ': 'o', 'Ợ': 'o', 'Ở': 'o', 'Ỡ': 'o',

	'Ù': 'u', 'Ú': 'u', 'Ụ': 'u', 'Ủ': 'u', 'Ũ': 'u',
	'Ư': 'u', 'Ừ': 'u', 'Ứ': 'u', 'Ự': 'u', 'Ử': 'u', 'Ữ': 'u',

	'Ỳ': 'y', 'Ý': 'y', 'Ỵ': 'y', 'Ỷ': 'y', 'Ỹ': 'y',

	'Đ': 'd',
}

func removeAccents(s string) string {
	if s == ""{ return "" }

	buf := AcquireBuffer()
	defer ReleaseBuffer(buf)

	lastWasSpace := true

	for _, r := range s {
		target, ok := viMap[r]; 
		if !ok {
            // Xử lý ASCII & Lowercase
            if r < 128 {
                if r >= 'A' && r <= 'Z' {
                    target = r + 32
                } else {
                    target = r
                }
            } else {
                target = r
            }
        }	

		if target <= 32 {
			if !lastWasSpace {
                buf.WriteByte(' ')
                lastWasSpace = true
            }
            continue
		}

		buf.WriteRune(target)
		lastWasSpace = false
	}
	res := buf.String()
	return strings.TrimSpace(res)
}

func (c *SearchSubjectCache) LoadData(rawData []SearchSubject) {
	c.mu.Lock()
	defer c.mu.Unlock()

	n := len(rawData)
	c.subjects = make([]SearchSubject, n)
	c.idIndex = make(map[string]int, n)
	c.trigramIndex = make(map[string]BitSet, n*30)

	for i := range rawData {
		sub := &rawData[i]
		sub.searchID = removeAccents(rawData[i].SubjectID)
		sub.searchTitle = removeAccents(rawData[i].SubjectTitle)

		c.subjects[i] = *sub
		c.idIndex[sub.searchID] = i

		c.addTrigrams(sub.searchID, i)
		c.addTrigrams(sub.searchTitle, i)
	}
}

func (c *SearchSubjectCache) addTrigrams(s string, idx int) {
	n := len(s)
	if n == 0 { return }

	for size := 1; size <= ngramSize; size++ {
        for i := 0; i <= n-size; i++ {
            gram := s[i : i+size]
            if _, ok := c.trigramIndex[gram]; !ok {
                c.trigramIndex[gram] = NewBitSet(len(c.subjects))
            }
            c.trigramIndex[gram].Set(idx)
        }
    }
}

func (c *SearchSubjectCache) Search(keyword string, limit int) []SearchSubject {
	if limit <= 0 { limit = 20 }
	normalizedKeyword := removeAccents(keyword)
	if normalizedKeyword == "" { return nil }

	c.mu.RLock()
	defer c.mu.RUnlock()

	// 1. Exact Subject ID → trả ngay
	if idx, ok := c.idIndex[normalizedKeyword]; ok {
		return []SearchSubject{c.subjects[idx]}
	}

	// 2. Lấy candidates từ trigram index
	candidates := c.collectCandidates(normalizedKeyword)
	if candidates == nil { return nil }

	// 3. Filter chính xác + limit
	results := make([]SearchSubject, 0, limit)
	candidates.Iterate(func(idx int) bool {
        sub := &c.subjects[idx]
        if strings.Contains(sub.searchID, normalizedKeyword) || 
           strings.Contains(sub.searchTitle, normalizedKeyword) {
            results = append(results, *sub)
        }
        // Trả về false để dừng duyệt khi đủ limit
        return len(results) < limit
    })	

    return results	
}

func (c *SearchSubjectCache) collectCandidates(kw string) BitSet {
    grams := extractTrigrams(kw) // Hàm tách "abc" -> ["abc"]
    if len(grams) == 0 { return nil }

	if len(grams) == 1 { return c.trigramIndex[grams[0]] }
	
    first := c.getBitSetCopy(grams[0]) 
    if first == nil { return nil }

    for i := 1; i < len(grams); i++ {
        if nextSet, ok := c.trigramIndex[grams[i]]; ok {
            first.Intersect(nextSet)
        } else {
            return nil // Một trigram không tồn tại -> không có kết quả
        }
    }
    return first 
}

func extractTrigrams(s string) []string {
	if len(s) < ngramSize {
		return []string{s}
	}
	grams := make([]string, 0, len(s)-ngramSize+1)
	for i := 0; i <= len(s)-ngramSize; i++ {
		grams = append(grams, s[i:i+ngramSize])
	}
	return grams
}

func (c *SearchSubjectCache) getBitSetCopy(gram string) BitSet {
	if bs, ok := c.trigramIndex[gram]; ok {
		return bs.Clone()
	}
	return nil
}
package pages

// SimpleDetector is an alias for OrderedDetector, kept for compatibility
// with the engine test suite that expects a NewSimpleDetector constructor.
type SimpleDetector = OrderedDetector

// NewSimpleDetector creates a simple page detector that returns the first
// matching registered page.
func NewSimpleDetector() *SimpleDetector {
	return NewOrderedDetector()
}

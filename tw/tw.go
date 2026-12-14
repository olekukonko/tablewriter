package tw

// Operation Status Constants
// Used to indicate the success or failure of operations
const (
	DefaultCacheStringCapacity = 10 * 1024 // 10 KB
	Fail                       = -1        // Operation failed
	MinimumColumnWidth         = 8

	Pending = 0 // Operation failed

	Success = 1 // Operation succeeded
)

const (
	Column  = ":"
	CRLF    = "\r\n" // Windows line ending, normalized to NewLine
	Dash    = "-"
	Empty   = ""
	NewLine = "\n"
	Skip    = ""
	Space   = " "
)

// Feature State Constants
// Represents enabled/disabled states for features
const (
	Off     State = Fail    // Feature is disabled
	On      State = Success // Feature is enabled
	Unknown State = Pending // Feature is enabled
)

// Table Alignment Constants
// Defines text alignment options for table content
const (
	AlignCenter  Align = "center"  // Center-aligned text
	AlignDefault       = AlignLeft // Left-aligned text
	AlignLeft    Align = "left"    // Left-aligned text
	AlignNone    Align = "none"    // Center-aligned text
	AlignRight   Align = "right"   // Right-aligned text
)

const (
	Footer Position = "footer" // Table footer section
	Header Position = "header" // Table header section
	Row    Position = "row"    // Table row section
)

const (
	LevelHeader Level = iota // Topmost line position
	LevelBody                // LevelBody line position
	LevelFooter              // LevelFooter line position
)

const (
	LocationEnd    Location = "end"    // LevelFooter line position
	LocationFirst  Location = "first"  // Topmost line position
	LocationMiddle Location = "middle" // LevelBody line position
)

const (
	SectionFooter = "footer"
	SectionHeader = "header"
	SectionRow    = "row"
)

// Text Wrapping Constants
// Defines text wrapping behavior in table cells
const (
	WrapNone     = iota // No wrapping
	WrapNormal          // Standard word wrapping
	WrapTruncate        // Truncate text with ellipsis
	WrapBreak           // Break words to fit
)

// Cell Merge Constants
// Specifies cell merging behavior in tables

const (
	MergeNone         = iota // No merging
	MergeVertical            // Merge cells vertically
	MergeHorizontal          // Merge cells horizontally
	MergeBoth                // Merge both vertically and horizontally
	MergeHierarchical        // Hierarchical merging
)

// Special Character Constants
// Defines special characters used in formatting
const (
	CharBreak    = "↩" // Break character for wrapping
	CharEllipsis = "…" // Ellipsis character for truncation
)

const (
	SpotNone Spot = iota
	SpotTopLeft
	SpotTopCenter
	SpotTopRight
	SpotBottomLeft
	SpotBottomCenter // Default for legacy SetCaption
	SpotBottomRight
	SpotLeftTop
	SpotLeftCenter
	SpotLeftBottom
	SpotRightTop
	SpotRightCenter
	SpotRIghtBottom
)

type Spot int

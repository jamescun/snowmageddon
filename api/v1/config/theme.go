package configv1

// Theme configures the text shown to users who interact with the bot, allowing
// for seasonal themes to be applied.
type Theme struct {
	// Item is the name of the item being thrown, i.e. a snowball.
	Item Text `json:"item"`

	// Messages optionally configures a random message to be displayed after a
	// hit or a miss.
	Messages Messages `json:"messages"`
}

// Text configures the variants of a message to be displayed.
type Text struct {
	// Text is the basic form of text to display when not related to a count.
	Text string `json:"text,omitempty"`

	// None is the form of text to display for a zero value.
	None string `json:"none,omitempty"`

	// Single is the singular form of the text to display.
	Single string `json:"single,omitempty"`

	// Plural is the plural form of the text to display.
	Plural string `json:"plural,omitempty"`
}

// Get returns the first appropriate string configured for [Text], or the given
// default value if none are configured.
func (t Text) Get(defaultValue string) string {
	switch {
	case t.Text != "":
		return t.Text
	case t.Plural != "":
		return t.Plural
	case t.None != "":
		return t.None
	case t.Single != "":
		return t.Single

	default:
		return defaultValue
	}
}

// Count returns the first appropriate string configured for [Text] and the
// given count, or the given default value if none are configured.
func (t Text) Count(count int, defaultValue string) string {
	switch count {
	case 0:
		switch {
		case t.None != "":
			return t.None
		case t.Plural != "":
			return t.Plural
		case t.Text != "":
			return t.Text
		}

	case 1:
		switch {
		case t.Single != "":
			return t.Single
		case t.Plural != "":
			return t.Plural
		case t.None != "":
			return t.None
		case t.Text != "":
			return t.Text
		}

	default:
		switch {
		case t.Plural != "":
			return t.Plural
		case t.None != "":
			return t.None
		case t.Single != "":
			return t.Single
		case t.Text != "":
			return t.Text
		}
	}

	return defaultValue
}

// Messages optionally configures a random message and modifier to be displayed
// for a hit or a miss.
type Messages struct {
	// Hit is a random message to be displayed after a successful hit.
	Hit []string `json:"hit,omitempty"`

	// Miss is a random message to be displayed after a missed hit.
	Miss []string `json:"miss,omitempty"`

	// Modifier is a random adjective to apply to the throw.
	Modifier []string `json:"modifier,omitempty"`
}

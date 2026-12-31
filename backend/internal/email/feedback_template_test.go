package email_test

import (
	"testing"

	"legnaris/backend/internal/email"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderer_Feedback(t *testing.T) {
	renderer, err := email.NewRenderer()
	require.NoError(t, err)

	t.Run("Edge: markup in the message stays literal in the HTML body", func(t *testing.T) {
		rendered, err := renderer.Render(email.PurposeFeedback, email.Data{Feedback: &email.Feedback{
			Category: "bug", Message: "<script>x</script>", SenderEmail: "s@example.com", SenderUsername: "sam",
		}})
		require.NoError(t, err)
		assert.Equal(t, "New Legnaris feedback: bug", rendered.Subject)
		assert.Contains(t, rendered.Text, "<script>x</script>")
		assert.NotContains(t, rendered.HTML, "<script>")
		assert.Contains(t, rendered.HTML, "s@example.com")
	})

	t.Run("Error: a missing feedback block does not render", func(t *testing.T) {
		_, err := renderer.Render(email.PurposeFeedback, email.Data{})
		require.Error(t, err)
	})
}

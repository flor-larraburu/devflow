package gitlab

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Email    string `json:"email"`
}

type TokenInfo struct {
	ID        int      `json:"id"`
	Name      string   `json:"name"`
	Revoked   bool     `json:"revoked"`
	Active    bool     `json:"active"`
	Scopes    []string `json:"scopes"`
	ExpiresAt string   `json:"expires_at"`
}

func (c *Client) CurrentUser() (*User, error) {
	var u User
	if err := c.doJSON("GET", "/api/v4/user", nil, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

// CurrentToken devuelve la info del PAT en uso (GitLab 16+ via /personal_access_tokens/self).
// Puede devolver (nil, nil) si el endpoint no existe en la versión del GitLab.
func (c *Client) CurrentToken() (*TokenInfo, error) {
	var t TokenInfo
	if err := c.doJSON("GET", "/api/v4/personal_access_tokens/self", nil, &t); err != nil {
		return nil, err
	}
	return &t, nil
}

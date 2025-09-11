package handlers

type GithubEmail struct {
	Email    string `json:"email"`
	Verified bool   `json:"verified"`
	Primary  bool   `json:"primary"`
}

type GithubUser struct {
	ID    int    `json:"id"`
	Email string `json:"email"`
	Login string `json:"login"`
}

type UsernameRequest struct {
	Token    string `json:"token"`
	Username string `json:"username"`
}

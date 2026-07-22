package lib

type Response struct {
	Succsess bool   `json:"success"`
	Massage  string `json:"massage,omitempty"`
	Results  any    `json:"results,omitempty"`
	Token    string `json:"token,omitempty"`
}

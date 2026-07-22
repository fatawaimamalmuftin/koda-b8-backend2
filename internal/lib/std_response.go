package lib

type Response struct {
	Succsess bool   `json:"success"`
	Massage  string `json:"massage"`
	Results  any    `json:"results,omitempty"`
	Token    string `json:"token,omitempty"`
}

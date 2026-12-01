package api

import (
	"errors"
	"net/http"

	"example.com/Gironde_API_G5/dto"
)

func (c *Client) Login(
	email string,
	password string,
) (*dto.AuthResponse, error) {

	c.Token = ""

	request := dto.LoginRequest{
		Email:    email,
		Password: password,
	}

	var response dto.AuthResponse

	err := c.Request(
		http.MethodPost,
		"/api/auth/login",
		request,
		&response,
	)

	if err != nil {
		return nil, err
	}

	if !response.Success || response.Token == "" {
		return nil, errors.New("connexion impossible")
	}

	c.Token = response.Token

	return &response, nil
}

func (c *Client) Me() (*dto.AuthResponse, error) {

	var response dto.AuthResponse

	err := c.Request(
		http.MethodGet,
		"/api/auth/me",
		nil,
		&response,
	)

	if err != nil {
		return nil, err
	}

	return &response, nil
}

func (c *Client) Logout() {
	c.Token = ""
}

func (c *Client) Register(
	firstname string,
	lastname string,
	email string,
	password string,
) (*dto.AuthResponse, error) {

	request := dto.RegisterRequest{
		Firstname: firstname,
		Lastname:  lastname,
		Email:     email,
		Password:  password,
	}

	var response dto.AuthResponse

	err := c.Request(
		http.MethodPost,
		"/api/auth/register",
		request,
		&response,
	)

	if err != nil {
		return nil, err
	}

	if !response.Success {
		return nil, errors.New(response.Message)
	}

	return &response, nil
}

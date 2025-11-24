package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type Location struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type listLocation struct {
	Count    int        `json:"count"`
	Next     string     `json:"next"`
	Previous string     `json:"previous"`
	Results  []Location `json:"results"`
}

func (lL listLocation) isEmpty() bool {
	if lL.Count == 0 && lL.Next == "" && len(lL.Results) == 0 {
		return true
	}
	return false
}

func commandMap(args ...string) error {
	var response *http.Response
	var err error
	var url_get string

	if listLocal.isEmpty() {
		url_get = "https://pokeapi.co/api/v2/" + "location-area/?limit=20"
	} else {
		url_get = listLocal.Next
	}

	var body []byte

	if _, ok := cache.Get(url_get); ok {
		body, _ = cache.Get(url_get)
	} else {

		response, err = http.Get(url_get)
		body, err = io.ReadAll(response.Body)
		defer response.Body.Close()

		if err != nil {
			fmt.Println(err)
		}

		if response.StatusCode > 299 {
			fmt.Errorf("Response failed with status code: %d and\nbody: %s\n", response.StatusCode, body)
		}
		if err != nil {
			fmt.Errorf("%v", err)
		}

		cache.Add(response.Request.URL.String(), body)
	}

	err = json.Unmarshal(body, &listLocal)
	if err != nil {
		fmt.Errorf("%v", err)
	}

	for _, v := range listLocal.Results {
		fmt.Println(v.Name)
	}
	return nil
}

func commandMapb(args ...string) error {
	var response *http.Response
	var err error
	var body []byte
	if listLocal.isEmpty() || listLocal.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	if _, ok := cache.Get(listLocal.Previous); ok {
		body, _ = cache.Get(listLocal.Previous)
	} else {
		response, err = http.Get(listLocal.Previous)
		if err != nil {
			fmt.Errorf("%v", err)
		}
		body, err = io.ReadAll(response.Body)
		defer response.Body.Close()

		if response.StatusCode > 299 {
			fmt.Errorf("response failed with status code: %d and\nbody: %s", response.StatusCode, body)
			return errors.New("response failed")
		}
		cache.Add(response.Request.URL.String(), body)
	}
	err = json.Unmarshal(body, &listLocal)
	if err != nil {
		return err
	}
	for _, v := range listLocal.Results {
		fmt.Println(v.Name)
	}
	return nil
}

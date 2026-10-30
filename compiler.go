package main

import (
	"errors"
)

const (
	OPAREN = "oparen"
	CPAREN = "cparen"
	NUM = "num"
	NAME = "name"
)
type Token struct{
	Type string
	Literal string
}

func NewToken(ch string, tokenType string) Token{
	return Token{Type: tokenType, Literal: ch}
}

func isNumber(ch byte) bool{
	return ch >= '0' && ch <= '9'
}
func isLetter(ch byte) bool{
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

func getName(start int, input string) (string, int){
	end := start
	for isLetter(input[end]){
		end++
	}
	return input[start:end], end
}

func getNumber(start int, input string) (string, int){
	end := start
	for isNumber(input[end]){
		end++
	}
	return input[start:end], end
}

func tokenizer(input string) ([]Token, error){
	tokens := []Token{}
	cursor := 0
	for cursor < len(input){
		ch := input[cursor]
		//check bracket
		if ch == '('{
			token := NewToken(string(ch), OPAREN)
			tokens = append(tokens, token)

		} else if ch == ')'{
			token := NewToken(string(ch), CPAREN)
			tokens = append(tokens, token)

		} else if isNumber(byte(ch)){ //check numbers
			name, temp := getNumber(cursor, input)
			cursor = temp
			token := NewToken(name, NUM)
			tokens = append(tokens, token)
			continue

		} else if isLetter(byte(ch)){ //check name
			name, temp := getName(cursor, input)
			cursor = temp
			token := NewToken(name, NAME)
			tokens = append(tokens, token)
			continue

		} else if ch == ' '{
			cursor++
			continue
		} else{
			return nil, errors.New("Invalid character")
		}
		cursor++

	}

	return tokens, nil
}


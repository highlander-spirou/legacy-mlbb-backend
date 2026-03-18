package core

import (
	"errors"
	"fmt"
	"os"
)

func FolderExist(path string) error {
	fileInfo, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%s is not exist", path)
		} else {
			return errors.New("error checking for path, permission denied")
		}
	}
	if !fileInfo.IsDir() {
		return errors.New("path is not a folder")
	}
	return nil
}

func FileExist(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

/*
Reduce applies the reducer to each item in a slice, then accumulate the value

- S is the type of the original slice

- R is the type of the reducer function
*/
func Reduce[S any, R any](slice []S, reducer func(R, S) R, initialValue R) R {
	accumulator := initialValue
	for _, item := range slice {
		accumulator = reducer(accumulator, item)
	}
	return accumulator
}

// Diff returns elements that are in incoming but not in original
func Diff[T comparable](original, incoming []T) []T {
	origSet := make(map[T]struct{}, len(original))
	for _, v := range original {
		origSet[v] = struct{}{}
	}

	var diff []T
	for _, v := range incoming {
		if _, exists := origSet[v]; !exists {
			diff = append(diff, v)
		}
	}

	return diff
}

// Filter creates a new slice contains all the elements that matches the predicate
func Filter[T any](s []T, predicate func(T) bool) []T {
	result := make([]T, 0, len(s))
	for _, v := range s {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

func BoolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

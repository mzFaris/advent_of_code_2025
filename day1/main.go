package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type Rotation struct {
	direction byte
	distance  int
}

const RIGHT_END_DIAL = 99
const LEFT_END_DIAL = 0

func main() {
	rotations := getRotations()
	password := 0
	current := 50
	for _, rotation := range rotations {
		if rotation.direction == 'L' {
			current = getCurrentWhenL(current, rotation.distance)
		} else {
			current = getCurrentWhenR(current, rotation.distance)
		}

		if current == LEFT_END_DIAL {
			password++
		}
	}

	fmt.Println(password)
}

func getCurrentWhenR(current int, distance int) int {
	for distance > 0 {
		if current+distance > RIGHT_END_DIAL {
			distance = distance - ((RIGHT_END_DIAL + 1) - current)
			current = LEFT_END_DIAL
		} else {
			break
		}
	}
	return current + distance
}

func getCurrentWhenL(current int, distance int) int {
	for distance > 0 {
		if current-distance < LEFT_END_DIAL {
			distance -= current + 1
			current = RIGHT_END_DIAL
		} else {
			break
		}
	}
	return current - distance
}

func getRotations() []Rotation {
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(file)
	rotations := make([]Rotation, 0)
	for scanner.Scan() {
		line := scanner.Text()
		distance, err := strconv.Atoi(line[1:])
		if err != nil {
			panic(err)
		}
		rotations = append(rotations, Rotation{
			direction: line[0],
			distance:  distance,
		})
	}

	return rotations
}

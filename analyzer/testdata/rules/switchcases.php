<?php

namespace Rules\Cases;

enum Suit
{
    case Hearts;
    case Spades;
}

/** @param 'a'|'b' $ab */
function cases(int $i, string $s, string $ab, bool $b, Suit $suit, mixed $m): void
{
    switch ($i) {
        case 1:
            echo 1;
            break;
        case 2:
        case 1:
            echo 2;
            break;
        case '1':
            echo 3;
            break;
        case 1.0:
            echo 3;
            break;
        case 'abc':
            echo 3;
            break;
    }
    switch ($ab) {
        case 'a':
            echo 1;
            break;
        case 'b':
            echo 2;
            break;
        case 'c':
            echo 3;
            break;
    }
    switch ($ab) {
        case 'c':
            echo 3;
            break;
        case 'a':
            echo 1;
            break;
        case 'b':
            echo 2;
            break;
        default:
            echo 4;
    }
    switch (true) {
        case $b:
            echo 1;
            break;
        case is_int($i):
            echo 1;
            break;
        case $i > 4:
            echo 2;
            break;
    }
    switch (true) {
        case $i > 4:
            echo 2;
            break;
        case is_string($i):
            echo 2;
            break;
        case true:
            echo 2;
            break;
    }
    switch ($suit) {
        case Suit::Hearts:
            echo 1;
            break;
        case Suit::Hearts:
            echo 2;
            break;
        case Suit::Spades:
            echo 2;
            break;
    }
    switch ($suit) {
        case Suit::Hearts:
            echo 1;
            break;
        case Suit::Spades:
            echo 2;
            break;
        case 5:
            echo 2;
            break;
    }
    switch ($m) {
        case 1:
            echo 1;
            break;
        case true:
            echo 2;
            break;
        case 'x':
            echo 2;
            break;
        case 'x':
            echo 2;
            break;
        case null:
            echo 2;
            break;
        case '':
            echo 2;
            break;
        case false:
            echo 2;
            break;
        case 0:
            echo 2;
            break;
    }
}

const ONE = 1;

function more(int $i, ?string $s, float $f): int
{
    switch ($i) {
        case ONE:
            return 1;
        case 1:
            return 2;
    }
    $x = 5;
    switch ($x) {
        case 5:
            return 1;
        case 6:
            return 2;
    }
    switch ($s) {
        case null:
            return 1;
        case 'a':
        case 'b':
            return 2;
        case 'a':
            return 3;
    }
    switch (strlen('abc')) {
        case 3:
            return 4;
        default:
            return 5;
    }
}

function fallsThrough(int $i): void
{
    switch ($i) {
        case $i:
            echo 1;
        case 2:
            echo 2;
    }
    switch (false) {
        case $i === 1:
            echo 1;
            break;
        case is_int($i):
            echo 1;
            break;
    }
}

<?php

namespace Rules\EnumSwitches;

enum Suit
{
    case Hearts;
    case Spades;
}

function all(Suit $s): int
{
    switch ($s) {
        case Suit::Hearts:
            return 1;
        case Suit::Spades:
            return 2;
    }
}

function partial(Suit $s): int
{
    switch ($s) {
        case Suit::Hearts:
            return 1;
    }
}

/** @param 'a'|'b' $s */
function strings(string $s): int
{
    switch ($s) {
        case 'a':
            $x = 1;
            break;
        case 'b':
            $x = 2;
            break;
    }

    return $x;
}

/** @param 1|2 $s */
function thrown(int $s): int
{
    switch ($s) {
        case 1:
            return 1;
        case 2:
            throw new \Exception();
    }
    echo 'x';
}

function flags(bool $b): int
{
    switch ($b) {
        case true:
            return 1;
        case false:
            return 0;
    }
}

function truth(int $i): int
{
    switch (true) {
        case $i > 1:
            return 1;
        case $i <= 1:
            return 0;
    }
}

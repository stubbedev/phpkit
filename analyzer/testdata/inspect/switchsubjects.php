<?php

namespace SwitchSubjects;

function text(string $s): string
{
    switch ($s) {
        case 'a':
            $one = $s;
            return $one;
        case 'b':
        case 'c':
            $two = $s;
            return $two;
        case '1':
            $numeric = $s;
            return $numeric;
        default:
            $rest = $s;
            return $rest;
    }
}

function integer(int $n): int
{
    switch ($n) {
        case 1:
            $one = $n;
            return $one;
        case '2':
            $two = $n;
            return $two;
    }
    return $n;
}

function nullable(?string $s): ?string
{
    switch ($s) {
        case 'a':
            $a = $s;
            return $a;
        case '':
            $empty = $s;
            return $empty;
    }
    $rest = $s;
    return $rest;
}

<?php

namespace App\LimitedPieces;

function second(string $text): string
{
    return explode(':', $text, 2)[1];
}

function third(string $text): string
{
    [$first, $second, $third] = explode(':', $text, 3);

    return $first . $second . $third;
}

function whole(string $text): string
{
    return explode(':', $text, 1)[0] . explode(':', $text, 0)[0];
}

function fourth(string $text): string
{
    return explode(':', $text, 4)[1];
}

function defaulted(string $text): string
{
    [$first, $second] = explode(':', $text, 2) + [1 => 'none'];

    return $first . $second;
}

function checked(string $text): string
{
    if (!\str_contains($text, ':')) {
        return '';
    }
    [$first, $second] = explode(':', $text, 2);

    return $first . $second;
}

function thirdOfChecked(string $text): string
{
    if (!str_contains($text, ':')) {
        return '';
    }
    [, $second, $third] = explode(':', $text, 3);

    return $second . $third;
}

function remembered(string $text): string
{
    $divided = str_contains($text, ':');
    if (!$divided) {
        return '';
    }
    [$first, $second] = explode(':', $text, 2);

    return $first . $second;
}

function forgotten(string $text): string
{
    $divided = str_contains($text, ':');
    $text .= 'more';
    if (!$divided) {
        return '';
    }
    [$first, $second] = explode(';', $text, 2);

    return $first . $second;
}

function counted(string $text): string
{
    $parts = explode(':', $text, 2);
    if (\count($parts) === 1) {
        return $parts[0];
    }

    return $parts[1];
}

function countedOther(string $text): string
{
    $parts = explode(':', $text, 3);
    if (\count($parts) === 1) {
        return $parts[0];
    }

    return $parts[2];
}

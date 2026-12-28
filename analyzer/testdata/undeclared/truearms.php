<?php

namespace Undeclared\TrueArms;

function notTheSameAsTrue(string $text)
{
    return match (true) {
        $text => 1,
        default => $text,
    };
}

function perhapsTrue(string|bool $value)
{
    return match (true) {
        $value => $value,
        default => $value,
    };
}

function perhapsFalse(string|bool $value)
{
    return match (false) {
        $value => $value,
        default => $value,
    };
}

function tested(int|string|null $value)
{
    return match (true) {
        is_int($value) => $value,
        $value === null => 'none',
        default => $value,
    };
}

function several(string $text, bool $wanted)
{
    return match (true) {
        !$text, $wanted => $text,
        default => [$text, $wanted],
    };
}

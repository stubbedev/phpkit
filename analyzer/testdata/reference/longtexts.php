<?php

namespace LongTexts;

function known(): bool
{
    $text = 'ab';
    $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text;
    $text .= $text; $text .= $text; $text .= $text; $text .= $text;

    return $text === 'ab';
}

function longer(): bool
{
    $text = 'ab';
    $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text;
    $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text;
    $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text;
    $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text;
    if ($text === '' || $text === '0') {
        return false;
    }

    return strtolower($text) === $text;
}

function digits(): float
{
    $digits = '1';
    $digits .= $digits; $digits .= $digits; $digits .= $digits; $digits .= $digits; $digits .= $digits; $digits .= $digits; $digits .= $digits; $digits .= $digits;
    $digits .= $digits; $digits .= $digits; $digits .= $digits; $digits .= $digits; $digits .= $digits; $digits .= $digits; $digits .= $digits;

    return $digits + 1;
}

function spaces(): bool
{
    $spaces = ' ';
    $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces;
    $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces;
    $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces;
    $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces; $spaces .= $spaces;

    return $spaces === '';
}

/** @param int $given */
function shown($given): void
{
}

function nested(): void
{
    $held = [1, 'x'];
    $held = [$held, $held]; $held = [$held, $held]; $held = [$held, $held]; $held = [$held, $held];
    $held = [$held, $held]; $held = [$held, $held]; $held = [$held, $held]; $held = [$held, $held];
    $held = [$held, $held]; $held = [$held, $held]; $held = [$held, $held]; $held = [$held, $held];
    $held = [$held, $held]; $held = [$held, $held]; $held = [$held, $held]; $held = [$held, $held];
    $held = [$held, $held]; $held = [$held, $held]; $held = [$held, $held]; $held = [$held, $held];
    shown($held);
    shown(array_unique($held));
}

function text(): void
{
    $text = 'äö';
    $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text; $text .= $text;
    $text .= $text; $text .= $text; $text .= $text; $text .= $text;
    shown($text);
}

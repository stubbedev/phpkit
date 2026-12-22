<?php

function fillUntyped(&$filled): void
{
    $filled = 'filled';
}

function fillTyped(string &$filled): void
{
    $filled = 'typed';
}

function passedByReference(): array
{
    $variable = 1;
    fillUntyped($variable);
    $row = ['a' => 1, 'b' => 2];
    fillUntyped($row['a']);
    fillTyped($row['b']);
    $sorted = [3, 1];
    sort($sorted);

    return [$variable, $row, $sorted];
}

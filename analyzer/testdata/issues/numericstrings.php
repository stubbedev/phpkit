<?php

namespace NumericStrings;

function add(): void
{
    echo '1e999' + 1;
    echo "\v1" + 1;
    echo '0x1p-2' + 1;
    echo '1_0' + 1;
}

function divide(int $n): int
{
    try {
        return (int) ($n / '0.0');
    } catch (\DivisionByZeroError) {
        return 0;
    }
}

function divideByOne(int $n): int
{
    try {
        return (int) ($n / '1.0');
    } catch (\DivisionByZeroError) {
        return 0;
    }
}

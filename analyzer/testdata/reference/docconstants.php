<?php

namespace Docconstants;

const LOCAL_A = 1;
const LOCAL_B = 'b';

class Nothing
{
}

/** @param MB_CASE_UPPER|MB_CASE_LOWER $m */
function one(int $m): void
{
}

/** @param LOCAL_A|LOCAL_B $m */
function two(int|string $m): void
{
}

/** @param \MB_CASE_UPPER|\SORT_ASC $m */
function three(int $m): void
{
}

/** @param PHP_INT_MAX $m */
function four(int $m): void
{
}

/** @param \Docconstants\LOCAL_A $m */
function five(int $m): void
{
}

/** @param MB_CASE_UPPER $m */
function six(int $m): void
{
}

/** @param NOT_THERE|MB_CASE_UPPER $m */
function seven(int $m): void
{
}

/** @return MB_CASE_UPPER|MB_CASE_LOWER */
function gives(): int
{
    return 5;
}

function f(int $i, string $s): void
{
    one($i);
    one(\MB_CASE_UPPER);
    two($i);
    two($s);
    two('b');
    three($i);
    four($i);
    five($i);
    six($i);
    seven($i);
    one(gives());
}

<?php

namespace App\RangeThrows;

/** @return list<int> */
function ascending(): array
{
    try {
        return range(1, 10);
    } catch (\ValueError $e) {
        return [];
    }
}

/** @return list<int> */
function stepped(): array
{
    try {
        return range(10, 1, 3);
    } catch (\ValueError $e) {
        return [];
    }
}

/** @return list<int> */
function tooWide(): array
{
    try {
        return range(1, 10, 10);
    } catch (\ValueError $e) {
        return [];
    }
}

/** @return list<int> */
function single(): array
{
    try {
        return range(5, 5);
    } catch (\ValueError $e) {
        return [];
    }
}

/** @return list<int> */
function zeroStep(): array
{
    try {
        return range(1, 5, 0);
    } catch (\ValueError $e) {
        return [];
    }
}

/** @return list<int> */
function dynamic(int $end): array
{
    try {
        return range(1, $end);
    } catch (\ValueError $e) {
        return [];
    }
}

/** @return list<int> */
function huge(): array
{
    try {
        return range(0, 100000000);
    } catch (\ValueError $e) {
        return [];
    }
}

/** @return list<float> */
function floats(): array
{
    try {
        return range(1.0, 2.0, 0.5);
    } catch (\ValueError $e) {
        return [];
    }
}

/** @return list<string> */
function letters(): array
{
    try {
        return range('a', 'z');
    } catch (\ValueError $e) {
        return [];
    }
}

/** @return list<string> */
function lettersBackwards(): array
{
    try {
        return range('a', 'z', -1);
    } catch (\ValueError $e) {
        return [];
    }
}

/** @return list<int|float> */
function hugeFloat(): array
{
    try {
        return range(0, 1e300);
    } catch (\ValueError $e) {
        return [];
    }
}

/** @return list<int> */
function longMedium(): array
{
    try {
        return range(0, 1000);
    } catch (\ValueError $e) {
        return [];
    }
}

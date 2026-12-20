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

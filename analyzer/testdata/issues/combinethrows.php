<?php

namespace App\CombineThrows;

/** @return array<string, int> */
function paired(): array
{
    try {
        return array_combine(['a', 'b'], [1, 2]);
    } catch (\ValueError $e) {
        return [];
    }
}

/** @return array<string, int> */
function unequal(): array
{
    try {
        return array_combine(['a', 'b'], [1]);
    } catch (\ValueError $e) {
        return [];
    }
}

/**
 * @param array{'x', 'y'} $keys
 * @param array{int, int} $values
 * @return array<string, int>
 */
function shapes(array $keys, array $values): array
{
    try {
        return array_combine($keys, $values);
    } catch (\ValueError $e) {
        return [];
    }
}

/**
 * @param array{string, string} $keys
 * @param array{int, int} $values
 * @return array<string, int>
 */
function unknownKeys(array $keys, array $values): array
{
    try {
        return array_combine($keys, $values);
    } catch (\ValueError $e) {
        return [];
    }
}

/**
 * @param list<string> $keys
 * @param list<int> $values
 * @return array<string, int>
 */
function lists(array $keys, array $values): array
{
    try {
        return array_combine($keys, $values);
    } catch (\ValueError $e) {
        return [];
    }
}

/** @return array<int|string, int> */
function mixedScalars(): array
{
    try {
        return array_combine([1, 1.5, true, null], [1, 2, 3, 4]);
    } catch (\ValueError $e) {
        return [];
    }
}

/**
 * @param list<\stdClass|string> $objects
 * @param list<\stdClass|int> $keyed
 * @param list<int> $values
 */
function discarded(array $objects, array $keyed, array $values): void
{
    array_combine($objects, $values);
    array_combine($keyed, $values);
}

/**
 * @param array{0: string, 1?: string} $keys
 * @param array{0: int, 1?: int} $values
 * @return array<string, int>
 */
function optional(array $keys, array $values): array
{
    try {
        return array_combine($keys, $values);
    } catch (\ValueError $e) {
        return [];
    }
}

<?php

declare(strict_types=1);

namespace IndexedWrites;

/**
 * @param list<int> $xs
 * @return list<int>
 */
function bubble(array $xs): array
{
    for ($i = 0; $i < count($xs); $i++) {
        for ($j = 0; $j < count($xs) - 1; $j++) {
            if ($xs[$j] > $xs[$j + 1]) {
                $t = $xs[$j];
                $xs[$j] = $xs[$j + 1];
                $xs[$j + 1] = $t;
            }
        }
    }
    return $xs;
}

/**
 * @param list<int> $xs
 * @return list<int>
 */
function doubled(array $xs): array
{
    for ($i = 0; $i < count($xs); $i++) {
        $xs[$i] = $xs[$i] * 2;
    }
    return $xs;
}

/**
 * @param list<int> $xs
 * @return list<int>
 */
function doubledCounted(array $xs): array
{
    $n = count($xs);
    for ($i = 0; $i < $n; $i++) {
        $xs[$i] *= 2;
    }
    return $xs;
}

/**
 * @param list<string> $xs
 * @return list<string>
 */
function swapped(array $xs): array
{
    for ($i = 0; $i < count($xs) - 1; $i++) {
        [$xs[$i], $xs[$i + 1]] = [$xs[$i + 1], $xs[$i]];
    }
    return $xs;
}

/**
 * @param list<string> $xs
 * @return list<string>
 */
function reversed(array $xs): array
{
    for ($i = 0, $j = count($xs) - 1; $i < $j; $i++, $j--) {
        $t = $xs[$i];
        $xs[$i] = $xs[$j];
        $xs[$j] = $t;
    }
    return $xs;
}

/**
 * @param list<int> $xs
 * @return list<int>
 */
function insertion(array $xs): array
{
    for ($i = 1; $i < count($xs); $i++) {
        $key = $xs[$i];
        $j = $i - 1;
        while ($j >= 0 && $xs[$j] > $key) {
            $xs[$j + 1] = $xs[$j];
            $j--;
        }
        $xs[$j + 1] = $key;
    }
    return $xs;
}

/**
 * @param list<int> $xs
 * @return list<int>
 */
function selection(array $xs): array
{
    $n = count($xs);
    for ($i = 0; $i < $n; $i++) {
        $min = $i;
        for ($j = $i + 1; $j < $n; $j++) {
            if ($xs[$j] < $xs[$min]) {
                $min = $j;
            }
        }
        $t = $xs[$i];
        $xs[$i] = $xs[$min];
        $xs[$min] = $t;
    }
    return $xs;
}

/**
 * @param list<int> $xs
 * @return list<int>
 */
function guarded(array $xs, int $i): array
{
    if ($i >= 0 && $i < count($xs)) {
        $xs[$i] = 5;
    }
    return $xs;
}

/**
 * @param list<int> $xs
 * @return list<int>
 */
function beyond(array $xs, int $i): array
{
    if ($i >= 0) {
        $xs[$i] = 5;
    }
    return $xs;
}

/**
 * @param list<int> $xs
 * @return list<int>
 */
function past(array $xs): array
{
    for ($i = 0; $i <= count($xs) + 1; $i += 2) {
        $xs[$i] = 5;
        if ($i > 50) {
            break;
        }
    }
    return $xs;
}

/**
 * @param list<int> $xs
 * @return list<int>
 */
function removed(array $xs, int $i, int $k): array
{
    if ($i >= 0 && $i < count($xs)) {
        unset($xs[$k]);
        $xs[$i] = 5;
    }
    return $xs;
}

/**
 * @param list<int> $xs
 * @return list<int>
 */
function popped(array $xs, int $i): array
{
    if ($i >= 0 && $i < count($xs)) {
        array_pop($xs);
        array_pop($xs);
        $xs[$i] = 5;
    }
    return $xs;
}

/**
 * @param list<int> $xs
 * @return list<int>
 */
function negative(array $xs, int $i): array
{
    if ($i < count($xs)) {
        $xs[$i] = 5;
    }
    return $xs;
}

/**
 * @param list<int> $xs
 * @return list<int>
 */
function atEnd(array $xs): array
{
    $xs[count($xs)] = 5;
    return $xs;
}

/**
 * @param array<int, int> $xs
 * @return list<int>
 */
function noList(array $xs, int $i): array
{
    if ($i >= 0 && $i < count($xs)) {
        $xs[$i] = 5;
    }
    return $xs;
}

class Heap
{
    /** @var list<int> */
    private array $xs = [];
    public function put(int $i, int $v): void
    {
        if ($i >= 0 && $i < count($this->xs)) {
            $this->xs[$i] = $v;
        }
    }

    public function swap(int $i, int $j): void
    {
        $n = count($this->xs);
        if ($i < 0 || $j < 0 || $i >= $n || $j >= $n) {
            return;
        }
        $t = $this->xs[$i];
        $this->xs[$i] = $this->xs[$j];
        $this->xs[$j] = $t;
    }

    public function bad(int $i, int $v): void
    {
        if ($i >= 0) {
            $this->xs[$i] = $v;
        }
    }
}

/**
 * @param list<list<int>> $m
 * @return list<list<int>>
 */
function grid(array $m): array
{
    for ($i = 0; $i < count($m); $i++) {
        for ($j = 0; $j < count($m[$i]); $j++) {
            $m[$i][$j] = 0;
        }
    }
    return $m;
}

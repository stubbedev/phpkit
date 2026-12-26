<?php

namespace ArrayPointers;

/**
 * @param non-empty-list<int> $all
 * @return array{int|false, int|null, bool, bool}
 */
function pointed(array $all): array
{
    return [current($all), key($all), pos($all) !== false, key($all) !== null];
}

/** @return array{int|false, int|null, bool, bool} */
function givenPastTheEnd(): array
{
    $all = [1, 2];
    next($all);
    next($all);

    return pointed($all);
}

/**
 * @param non-empty-list<int> $all
 * @return list<int>
 */
function walked(array $all): array
{
    $seen = [];
    while (($item = current($all)) !== false) {
        $seen[] = $item;
        next($all);
    }
    reset($all);
    while (($key = key($all)) !== null) {
        $seen[] = $key;
        next($all);
    }
    end($all);
    while (($item = pos($all)) !== false) {
        $seen[] = $item;
        prev($all);
    }

    return $seen;
}

/** @return list<int> */
function walkedList(): array
{
    return walked([1, 2, 3]);
}

/** @param non-empty-array<string, int> $all */
function advanced(array &$all): void
{
    next($all);
}

/** @param array<string, int> $all */
function emptied(array &$all): void
{
    $all = [];
}

/** @return list<string> */
function throughReferences(): array
{
    $all = ['a' => 1, 'b' => 2];
    $seen = [];
    while (key($all) !== null) {
        $seen[] = key($all);
        advanced($all);
    }
    if (current($all) === false) {
        $seen[] = 'past the end';
    }
    if (reset($all) === false) {
        $seen[] = 'never';
    }
    emptied($all);
    if (reset($all) === false && end($all) === false && key($all) === null) {
        $seen[] = 'emptied';
    }

    return $seen;
}

/**
 * @param non-empty-list<int> $all
 * @return list<int>
 */
function shifted(array $all): array
{
    $seen = [];
    while (($item = reset($all)) !== false) {
        $seen[] = $item;
        array_shift($all);
    }

    return end($all) === false ? $seen : [];
}

/** @return list<int> */
function shiftedList(): array
{
    return shifted([4, 5]);
}

final class Queue
{
    /** @var non-empty-list<int> */
    private array $jobs = [1, 2];

    /** @return list<int> */
    public function run(): array
    {
        $done = [];
        while (($job = current($this->jobs)) !== false) {
            $done[] = $job;
            $this->advance();
        }

        return $done;
    }

    private function advance(): void
    {
        next($this->jobs);
    }
}

/** @return list<int> */
function ran(): array
{
    return (new Queue)->run();
}

/** @param non-empty-list<int> $all */
function sure(array $all): bool
{
    return reset($all) !== false || end($all) !== false;
}

/** @param non-empty-list<int> $all */
function shown(array $all): void
{
    echo strlen(current($all)), strrev(key($all));
}

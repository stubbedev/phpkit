<?php

namespace ImpliedDifferences;

final class Box
{
    public bool $flag = false;
}

/** @param non-empty-list<int> $parts */
function combine(array $parts): Box
{
    return new Box();
}

/** @param list<array<string, Box>> $args */
function merged(array $args, bool $unknown): ?Box
{
    $keys = [];
    $all = true;
    $props = [];
    foreach ($args as $arg) {
        $added = false;
        foreach ($arg as $key => $type) {
            if (isset($props[$key])) {
                $was = $props[$key]->flag;
            }
            $props[$key] = $type;
            if ($unknown) {
                $added = true;
            }
        }
        if ($added) {
            $all = false;
            $keys[] = 1;
        }
    }
    $found = null;
    if ($keys) {
        $found = combine($keys);
    }
    return $all || $found === null ? null : $found;
}

/** @param list<array<string, Box>> $args */
function unrelated(array $args, bool $unknown): ?Box
{
    $keys = [];
    $all = true;
    $props = [];
    foreach ($args as $arg) {
        foreach ($arg as $key => $type) {
            if (isset($props[$key])) {
                $was = $props[$key]->flag;
            }
            $props[$key] = $type;
        }
        if ($unknown) {
            $all = false;
        }
        if ($arg !== []) {
            $keys[] = 1;
        }
    }
    $found = null;
    if ($keys) {
        $found = combine($keys);
    }
    return $all || $found === null ? null : $found;
}

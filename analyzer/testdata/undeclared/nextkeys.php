<?php

namespace Undeclared\NextKeys;

function afterTheLast(int $first, string $second)
{
    $items = [$first, $second];
    unset($items[1]);
    $items[] = 'new';

    return $items;
}

function afterAny(int $at)
{
    $items = [1, 2];
    unset($items[$at]);
    $items[] = 'new';

    return $items;
}

function afterAll()
{
    $items = [1];
    unset($items[0]);
    $items[] = 'new';
    unset($items[1]);
    $items['key'] = 1;
    $items[] = 'newer';

    return $items;
}

function afterTheFirst()
{
    $items = [1, 2];
    unset($items[0]);
    $items[] = 3;

    return $items;
}

function afterSome(bool $drop)
{
    $items = [1, 2];
    if ($drop) {
        unset($items[1]);
    }
    $kept = $items;
    $items[] = 3;

    return [$kept, $items];
}

function afterMade(bool $drop)
{
    $items = [1];
    if ($drop) {
        $items = [1, 2];
        unset($items[1]);
    }
    $items[] = 3;

    return $items;
}

function afterPopped()
{
    $items = [1, 5 => 2];
    $last = array_pop($items);
    $items[] = 3;
    $next = array_pop($items);
    $items[] = 4;

    return [$items, $last, $next];
}

function afterEach(int $times)
{
    $items = [0];
    for ($i = 0; $i < $times; $i++) {
        unset($items[$i]);
        $items[] = $i;
    }

    return $items;
}

function madeAnew(int $first, string $second)
{
    $items = [$first, $second];
    unset($items[1]);
    $spread = [...$items, 'new'];
    $filtered = array_filter($items);
    $filtered[] = 'new';

    return [$spread, $filtered];
}

function sortedAnew(int $first, string $second)
{
    $items = [$first, $second, 3];
    unset($items[2]);
    sort($items);
    $items[] = 'new';

    return $items;
}

function behindOthers(int $at)
{
    $items = [1, 2];
    unset($items[$at]);
    $left = $items;
    $items[0] = 'new';

    return [$items, $left];
}

function sortedByValue()
{
    $items = [2, 1];
    asort($items);
    $list = array_is_list($items);
    $values = array_values($items);

    return [$items, $list, $values];
}

function queue(string ...$names)
{
    $queue = $names;
    $done = [];
    while ($queue !== []) {
        $name = array_shift($queue);
        $done[] = $name;
        if ($name === 'a') {
            $queue[] = 'b';
        }
    }

    return $done;
}

function withoutNames(string $name)
{
    $names = ['a', 'b', 'c'];
    $at = array_search($name, $names, true);
    if ($at !== false) {
        unset($names[$at]);
    }

    return implode(',', $names);
}

/**
 * @param list<int> $numbers
 *
 * @return list<int>
 */
function takesAList(array $numbers): array
{
    return $numbers;
}

function listAfterUnset()
{
    $numbers = [1, 2];
    unset($numbers[1]);
    $list = takesAList($numbers);

    return $list;
}

function afterANegativeKeyPerhaps(bool $counted)
{
    $items = ['a' => 1];
    if ($counted) {
        $items[-3] = 1;
    }
    $items[] = 2;

    return $items;
}

function pushedAfterSome(bool $drop, string ...$more)
{
    $items = ['a', 'b', 'c'];
    if ($drop) {
        unset($items[2]);
    }
    unset($items[0]);
    array_push($items, ...$more);
    $count = countsNumbered($items);

    return $count;
}

/** @param array<int, string> $items */
function countsNumbered(array $items): int
{
    return count($items);
}

function keysPushedAfterSome(bool $drop, string ...$more)
{
    $items = ['a', 'b', 'c'];
    if ($drop) {
        unset($items[2]);
    }
    unset($items[0]);
    array_push($items, ...$more);

    $keys = array_keys($items);

    return $keys;
}

function keysPushedAfterANegativeOne(string ...$more)
{
    $items = [-5 => 'a'];
    array_push($items, 'b', ...$more);

    $keys = array_keys($items);

    return $keys;
}

function keysPushedAfterAllWereGone(string ...$more)
{
    $items = ['a'];
    unset($items[0]);
    array_push($items, ...$more);

    $keys = array_keys($items);

    return $keys;
}

/** @param array{4?: string, name?: string} $items */
function keysPushedAfterOptionalOnes(array $items, string ...$more)
{
    array_push($items, ...$more);

    $keys = array_keys($items);

    return $keys;
}

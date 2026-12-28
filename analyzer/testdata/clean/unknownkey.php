<?php

namespace App\UnknownKey;

/**
 * @param array<string, int> $more
 * @return array{total: int, ...<string, int>}
 */
function totals(array $more): array
{
    $out = ['total' => 0];
    foreach ($more as $name => $count) {
        $out[$name] = $count;
        $out['total'] += $count;
    }

    return $out;
}

function overwritten(string $key): string
{
    $kept = ['a' => 1, 'b' => 2];
    $kept[$key] = 'x';
    if (is_string($kept['a'])) {
        return $kept['a'];
    }

    return is_string($kept['b']) ? 'b' : (string) $kept['a'];
}

function added(string $key): int
{
    $kept = ['a' => 1];
    $kept[$key] = 2;

    return isset($kept['z']) && count($kept) === 2 ? $kept['z'] : count($kept);
}

function listed(int $at): bool
{
    $kept = ['a', 'b'];
    $kept[$at] = 'c';

    return array_is_list($kept) && count($kept) === 2;
}

/** @param list<array{0: string, 1: int}> $pairs */
function collected(array $pairs): string
{
    $options = ['size' => 1, 'color' => 'red'];
    foreach ($pairs as [$name, $value]) {
        if (isset($options[$name])) {
            $options[$name] = $value;
        }
    }

    return $options['size'] . $options['color'];
}

function dropped(string $key): bool
{
    $kept = ['a' => 1, 'b' => 2];
    $kept[$key] = 3;
    unset($kept['a']);

    return $kept === ['b' => 2];
}

/** @param array{name: string, age?: int} $person */
function person(array $person, string $field, int $value): string
{
    $changed = $person;
    $changed[$field] = $value;

    return isset($changed['age']) ? $changed['name'] . $changed['age'] : $person['name'];
}

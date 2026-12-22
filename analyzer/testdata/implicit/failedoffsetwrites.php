<?php

namespace App\Implicit\FailedOffsetWrites;

class Open
{
}

final class Sealed
{
}

final class Holder
{
    public int $count = 0;

    public string $label = '';

    public function store(mixed $key, mixed $value): void
    {
        $this->label[$key] = $value;
    }
}

function scalars(int $count, string $label, ?int $limit): void
{
    $count['a'] = 1;
    $count['b'] = 2;
    $label['a'] = 'x';
    $label['b'] = 'x';
    $limit['a'] = 1;
    $limit['b'] = 2;
}

function appended(string $label): void
{
    $label[] = 'x';
    $label[] = 'y';
}

function untouched(): void
{
    $flag = false;
    $flag['a'] = 1;
    $flag['b'] = 2;
}

function objects(Open $open, Sealed $sealed): void
{
    $open[0] = 1;
    $open[1] = 2;
    $sealed[0] = 1;
    $sealed[1] = 2;
}

function property(Holder $holder): void
{
    $holder->count['a'] = 1;
    $holder->count['b'] = 2;
}

/**
 * @param array<string, string> $labels
 * @param class-string $class
 */
function nested(array $labels, string $class, string $key, int $at, mixed $explicit): void
{
    $labels['a']['b'] = 'x';
    var_dump($labels['a']['c']);
    $labels[$key]['b'] = 'x';
    var_dump($labels[$key]['c']);
    $class[$at] = 'x';
    var_dump($class);
    $explicit['a']['b'] = 1;
    var_dump($explicit['a']['c']);
}

/**
 * @param \Closure(string): string $decode
 * @return array<string, mixed>
 */
function grouped(string $query, \Closure $decode): array
{
    $result = [];
    foreach (explode('&', $query) as $pair) {
        $key = $decode($pair);
        if (!array_key_exists($key, $result)) {
            $result[$key] = $pair;
        } else {
            if (!is_array($result[$key])) {
                $result[$key] = [$result[$key]];
            }
            $result[$key][] = $pair;
        }
    }

    return $result;
}

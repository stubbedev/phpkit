<?php

namespace Features\CreatedProperties;

final class Bag
{
    public int $known = 0;
}

final class Reads
{
    public function __get(string $name): mixed
    {
        return $name;
    }
}

final class Writes
{
    public function __set(string $name, mixed $value): void
    {
    }
}

final class Both
{
    public function __get(string $name): mixed
    {
        return $name;
    }

    public function __set(string $name, mixed $value): void
    {
    }
}

function fill(mixed &$value): void
{
    $value = 1;
}

function steps(): void
{
    $bag = new Bag();
    $bag->after++;
    ++$bag->before;
    $bag->joined .= 'a';
    $bag->filled ??= 1;
    $bag->after++;
}

function refers(): mixed
{
    $bag = new Bag();
    $one = &$bag->from;
    $bag->to = &$one;
    $many = [&$bag->item];
    [&$bag->part] = $many;
    fill($bag->given);
    fill($bag->nested['a']);

    return $one;
}

function offsets(): void
{
    $bag = new Bag();
    $bag->first['a'] = 1;
    $bag->pushed[] = 1;
    $bag->deep['a']['b'] = 1;
    $bag->joined['a'] .= 'a';
    unset($bag->unset['a']);
    $bag->first['b'] = 1;
    unset($bag->gone);
}

function loops(): void
{
    $bag = new Bag();
    foreach ([1] as $bag->each) {
    }
    foreach ($bag->walked as &$item) {
    }
    [$bag->listed] = [1];
}

function answered(Reads $reads, Writes $writes, Both $both): void
{
    $reads->stepped++;
    $reads->offset['a'] = 1;
    $first = &$reads->referred;
    $writes->stepped++;
    $writes->offset['a'] = 1;
    $second = &$writes->referred;
    $both->stepped++;
    $both->offset['a'] = 1;
    $third = &$both->referred;
}

function declared(Bag $bag): void
{
    $bag->known++;
    $reference = &$bag->known;
    fill($bag->known);
}

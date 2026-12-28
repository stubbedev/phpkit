<?php

declare(strict_types=1);

namespace Declared\Returns;

function named(bool $some): ?string
{
    if ($some) {
        return 'some';
    }

    return null;
}

function numbered(): string|int
{
    return named(true) ?? 5;
}

function chosen(int $which): string|int|null|false
{
    return match ($which) {
        1 => 'one',
        2 => 2,
        3 => null,
        default => false,
    };
}

function either(bool $yes): array|float
{
    return $yes ? [] : 1.5;
}

/** @return list<int> */
function counted(int $to): array
{
    $list = [];
    for ($i = 0; $i < $to; $i++) {
        $list[] = $i;
    }

    return $list;
}

/** @return array<string, float> */
function weighed(): array
{
    return ['light' => 0.5, 'heavy' => 12.5];
}

/** @return array{name: string, tags: list<string>}|null */
function described(string $line): ?array
{
    if ($line === '') {
        return null;
    }

    return ['name' => $line, 'tags' => explode(',', $line)];
}

function factorial(int $of): int
{
    if ($of < 2) {
        return 1;
    }

    return (int) ($of * factorial($of - 1));
}

/** @return \Generator<int, string, mixed, int> */
function spoken(): \Generator
{
    yield 'a';
    yield 'b';

    return 2;
}

function doubling(): \Closure
{
    return fn (int $x): int => $x * 2;
}

function silent(): void
{
    echo numbered();
}

function refused(): never
{
    throw new \LogicException('refused');
}

function guarded(mixed $value): string
{
    if (!is_string($value)) {
        refused();
    }

    return $value;
}

function tried(string $path): string|false
{
    try {
        return file_get_contents($path);
    } catch (\Throwable) {
        return false;
    }
}

function used(): void
{
    $name = named(false);
    $number = numbered();
    $choice = chosen(3);
    $either = either(false);
    foreach (counted(3) as $at => $count) {
        echo $at + $count;
    }
    foreach (weighed() as $label => $weight) {
        echo $label, $weight;
    }
    $described = described('a,b');
    if ($described !== null) {
        echo $described['name'], implode(' ', $described['tags']);
    }
    $factor = factorial(4);
    $all = spoken();
    foreach ($all as $word) {
        echo $word;
    }
    $doubled = doubling()($factor);
    silent();
    $tried = tried('a');
    echo guarded($name), $number, $doubled, $all->getReturn();
    var_dump($choice, $either, $tried);
}

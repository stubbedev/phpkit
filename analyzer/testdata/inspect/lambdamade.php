<?php

namespace Inspect\LambdaMade;

final class Holder
{
    public function __construct(private \Closure $made, public mixed $later)
    {
    }

    public function called(): mixed
    {
        return ($this->made)();
    }

    public function method(callable $made, mixed $later): mixed
    {
        return $made();
    }

    public static function named(callable $made, mixed $later): mixed
    {
        return $made();
    }
}

function run(callable $made, mixed $later = null): mixed
{
    return $made();
}

/** @param array<callable> $made */
function runFirst(array $made, mixed $later): mixed
{
    return $made[0]();
}

function byValue(int $x): void
{
    run(function () use ($x) {
        $assigned = $x;
    }, $x = 'text');
    run(function () use ($x) {
        $again = $x;
    }, $x);
    run(later: $x = 1.5, made: function () use ($x) {
        $behind = $x;
    });
}

function arrows(int $x, int $y): void
{
    $assigned = run(fn(): array => [$inner = $x], $x = 'text');
    $nested = run(fn(): array => (fn(): array => [$inner = $y])(), $y .= 'text');
}

function otherWrites(int $stepped, string $matched, int $referred, int $extracted, int $listed): void
{
    run(function () use ($stepped) {
        $before = $stepped;
    }, $stepped = $stepped / 4);
    run(function () use ($matched) {
        $before = $matched;
    }, preg_match('/t/', 'text', $matched));
    run(function () use ($referred) {
        $before = $referred;
    }, (function () use (&$referred) {
        $referred = 'text';
    })());
    run(function () use ($extracted) {
        $before = $extracted;
    }, extract(['extracted' => 'text']));
    run(function () use ($listed) {
        $before = $listed;
    }, [$listed] = ['text']);
}

function shared(int $x): void
{
    $alias = &$x;
    run(function () use ($x, $alias) {
        $before = $x;
        $same = $alias;
    }, $alias = 'text');
    $after = $x;
}

function kept(?array $items): void
{
    if (isset($items['key'])) {
        run(fn(): array => [$item = $items['key']], count($items));
    }
}

function places(int $method, int $static, int $made, int $mapped, int $listed, int $first): void
{
    $holder = new Holder(function () use ($made) {
        $before = $made;
    }, $made = 'text');
    $holder->called();
    $holder->method(function () use ($method) {
        $before = $method;
    }, $method = 'text');
    Holder::named(function () use ($static) {
        $before = $static;
    }, $static = 'text');
    array_map(function (string $each) use ($mapped) {
        $before = $mapped;
    }, [$mapped = 'text']);
    runFirst([function () use ($listed) {
        $before = $listed;
    }], $listed = 'text');
    runFirst([$first, function () use ($first) {
        $before = $first;
    }, $first = 'text'][1] instanceof \Closure ? [fn(): array => [$changed = $first]] : [], $first = 1.5);
}

function byReference(int $x): void
{
    run(function () use (&$x) {
        $later = $x;
    }, $x = 'text');
}

function decided(int $x): void
{
    $held = run($x ? fn(): int => 1 : fn(): int => 2, $x = null);
}

final class Held
{
    public function __construct(public mixed $value = 1)
    {
    }
}

function swap(Held &$held): void
{
    $held = new Held('text');
}

/** @param array<int, mixed> $items */
function write(array &$items): void
{
    $items = [1 => 'text'];
}

function look(Held $held): bool
{
    return $held->value !== null;
}

/** @param array<int, mixed> $items
 *  @param array<string, mixed> $opened */
function factsOfTheNew(Held $held, Held $other, array $items, int $at, array $opened): void
{
    run(fn(): array => [$old = $held->value], [swap($held), is_string($held->value) or exit()]);
    run(fn(): array => [$old = $items[$at]], [write($items), is_string($items[$at]) or exit()]);
    run(fn(): array => [$old = $other->value], [extract($opened), is_string($other->value) or exit()]);
}

/** @param array<string, mixed> $by */
function factsOfTheOld(Held $held, Held $seen, array $by): void
{
    if (!is_int($held->value) || !is_int($seen->value)) {
        return;
    }
    run(fn(): array => [$kept = $seen->value], look($seen));
    run(fn(): array => [$old = $held->value], swap($held));
    $swap = 'Inspect\\LambdaMade\\' . $by['swap'];
    run(fn(): array => [$old = $seen->value], [$swap($seen), is_string($seen->value) or exit()]);
}

byValue(5);
arrows(5, 6);
otherWrites(5, 'text', 5, 5, 5);
shared(5);
kept(['key' => 1]);
places(1, 2, 3, 4, 5, 6);
byReference(5);
decided(5);
factsOfTheNew(new Held(), new Held(), [1 => 1], 1, ['other' => new Held('text')]);
factsOfTheOld(new Held(), new Held(), ['swap' => 'swap']);

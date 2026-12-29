<?php

namespace App\Calls;

use function App\sink;

function id(string $s): string
{
    return $s;
}

function pick(bool $first, string $x, string $y = 'default'): string
{
    return $first ? $x : id($y);
}

function matchedCalls(): void
{
    $clean = id('clean');
    sink(id('dirty'));
    sink($clean);
}

function argumentsGiven(bool $first): void
{
    sink(pick($first, y: 'named', x: 'second'));
    sink(pick($first, ...['spread one', 'spread two']));
    sink(pick($first, ...['y' => 'spread y', 'x' => 'spread x']));
    sink(pick($first, 'only'));
}

function rest(string $param, string ...$rest): string
{
    sink($rest);

    return $rest[1] ?? $rest['key'] ?? $param;
}

function variadic(): void
{
    sink(rest('first', 'rest zero', 'rest one'));
    sink(rest('none', key: 'rest key'));
}

function all(): array
{
    return func_get_args();
}

function extra(): void
{
    sink(all('extra zero', 'extra one')[1]);
}

function swap(string &$into, string $value): void
{
    $into = trim($value);
}

function byReference(): void
{
    $left = 'before';
    swap($left, 'swapped');
    sink($left);
    preg_match('/s/', 'subject', $found);
    sink($found[0]);
}

function recurse(int $depth, string $text): string
{
    return $depth > 2 ? $text : recurse($depth + 1, $text . 'deeper');
}

function recursion(): void
{
    sink(recurse(0, 'root'));
}

function unknown(string $given): void
{
    sink($given);
    $name = 'App\Calls\id';
    sink($name('by name'));
    sink([new Magic(), 'called']('by array'));
    sink((new Magic())->called('by magic'));
    sink(Magic::made('by static magic'));
    sink(call_user_func('App\Calls\id', 'handed on'));
    sink(call_user_func_array(id(...), ['handed on in an array']));
}

final class Magic
{
    public function __call(string $name, array $arguments): mixed
    {
        return $arguments[0];
    }

    public static function __callStatic(string $name, array $arguments): mixed
    {
        return $arguments[0];
    }

    public function __invoke(string $text): string
    {
        return $text;
    }

    public function __get(string $name): string
    {
        return $name . 'got';
    }
}

function invoked(callable $any): void
{
    sink((new Magic())('invoked'));
    sink((new Magic())->nothing);
    sink(array_map(new Magic(), ['mapped'])[0]);
    sink($any('to any'));
}

invoked(fn(string $given): string => $given . 'from any');

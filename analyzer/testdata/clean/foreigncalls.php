<?php

declare(strict_types=1);

namespace ForeignCalls;

/** @implements \ArrayAccess<int, int> */
final class Box implements \ArrayAccess
{
    public ?Box $inner = null;

    public function __construct(public ?\Closure $call)
    {
    }

    public function run(): int
    {
        if ($this->call !== null) {
            ($this->call)();
        }
        return 1;
    }

    public function text(): string
    {
        return 'x' . $this;
    }

    public function __toString(): string
    {
        $this->run();
        return 'a';
    }

    public function __get(string $name): int
    {
        return $this->run();
    }

    public function offsetExists(mixed $offset): bool
    {
        return true;
    }

    public function offsetGet(mixed $offset): int
    {
        return $this->run();
    }

    public function offsetSet(mixed $offset, mixed $value): void
    {
    }

    public function offsetUnset(mixed $offset): void
    {
    }
}

final class Runs
{
    public function __construct(\Closure $call)
    {
        $call();
    }

    public static function now(\Closure $call): void
    {
        $call();
    }
}

final class Dying
{
    public ?Dying $inner = null;

    public function __construct(public ?\Closure $call = null)
    {
    }

    public function __destruct()
    {
        if ($this->call !== null) {
            ($this->call)();
        }
    }
}

function show(bool $holds): void
{
    echo $holds ? 'true' : 'false', "\n";
}

function runs(\Closure $call): void
{
    $call();
}

function text(Box $box): string
{
    return 'x' . $box;
}

function called(bool &$go, Box $box, \Closure $stop): void
{
    $go = true;
    $box->run();
    show($go === true);
    $go = true;
    runs($stop);
    show($go === true);
    $go = true;
    new Runs($stop);
    show($go === true);
    $go = true;
    Runs::now($stop);
    show($go === true);
    $go = true;
    echo text($box);
    show($go === true);
    $go = true;
    echo $box->text();
    show($go === true);
    $go = true;
    array_map('call_user_func', [$stop]);
    show($go === true);
    $go = true;
    call_user_func_array('call_user_func', [$stop]);
    show($go === true);
}

function unasked(bool &$go, Box $box): void
{
    $go = true;
    echo "$box";
    show($go === true);
    $go = true;
    echo $box[0];
    show($go === true);
}

function destroyed(bool &$go, \Closure $stop): void
{
    $dying = new Dying($stop);
    $go = true;
    unset($dying);
    show($go === true);
    $dying = new Dying($stop);
    $go = true;
    $dying = null;
    show($go === true);
    $outer = new Dying();
    $outer->inner = new Dying($stop);
    $go = true;
    $outer->inner = null;
    show($go === true);
    $all = [new Dying($stop)];
    $go = true;
    unset($all[0]);
    show($go === true);
    $all = [new Dying($stop)];
    $go = true;
    $all = [];
    show($go === true);
}

/** @return \Generator<int, int> */
function yields(bool &$go): \Generator
{
    $go = true;
    yield 1;
    show($go === true);
    $go = true;
    yield from [1];
    show($go === true);
}

$go = true;
$stop = function () use (&$go): void {
    $go = false;
};
called($go, new Box($stop), $stop);
unasked($go, new Box($stop));
destroyed($go, $stop);
foreach (yields($go) as $_) {
    $go = false;
}

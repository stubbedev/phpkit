<?php

namespace App\VoidCallables;

/** @param callable(): void $task */
function run(callable $task): void
{
    $task();
}

/** @param \Closure(): void $task */
function runClosure(\Closure $task): void
{
    $task();
}

/** @param callable(): mixed $task */
function runAny(callable $task): void
{
    $task();
}

final class Writer
{
    public function write(int $value): void
    {
        echo $value;
    }

    public function store(int $value): bool
    {
        return $value > 0;
    }

    public function dispatch(bool $flag): void
    {
        run(fn () => $flag && $this->write(1));
        run(fn () => $flag && $this->store(1));
        run(fn () => $flag || $this->write(1));
        run(fn (): int => 1);
        run(function () {
            return 1;
        });
        run(fn () => $this->write(1));
        run(fn () => null);
        run(fn () => throw new \LogicException());
        run(fn () => $flag ? $this->write(1) : null);
        runClosure(fn () => $flag && $this->write(1));
        runClosure(fn () => $this->write(1));
        runAny(fn () => $flag && $this->write(1));
    }
}

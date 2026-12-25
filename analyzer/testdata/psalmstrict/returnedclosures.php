<?php

namespace ReturnedClosures;

/** @template T */
interface Promise
{
    /** @return Promise<mixed> */
    public function then(callable $callback): Promise;
}

/** @return callable(int): Promise<string> */
function typed(Promise $promise): callable
{
    return static function (int $at) use ($promise): Promise {
        return $promise->then('strlen');
    };
}

/** @return callable(int): Promise<string> */
function untyped(Promise $promise): callable
{
    return static function (int $at) use ($promise) {
        return $promise->then('strlen');
    };
}

/** @return callable(int): (callable(int): Promise<string>) */
function nested(Promise $promise): callable
{
    return static function (int $at) use ($promise): callable {
        return static function (int $at) use ($promise): Promise {
            return $promise->then('strlen');
        };
    };
}

/** @return callable(int): (callable(int): string) */
function opaque(callable $callback): callable
{
    return static function (int $at) use ($callback): callable {
        return $callback;
    };
}

/** @return callable(int): string */
function held(mixed $value): callable
{
    $kept = static fn (int $at): mixed => $value;

    return $kept;
}

/** @return callable(int): string */
function arrow(mixed $value): callable
{
    return static fn (int $at) => $value;
}

/** @return callable(int): string */
function fits(string $value): callable
{
    return static fn (int $at) => $value;
}

/** @return callable(int): (callable(int): string) */
function arrows(mixed $value): callable
{
    return static fn (int $at) => static fn (int $by) => $value;
}

/** @param callable(int): Promise<string> $callback */
function takes(callable $callback): void {}

function passes(Promise $promise): void
{
    takes(static function (int $at) use ($promise): Promise {
        return $promise->then('strlen');
    });
}

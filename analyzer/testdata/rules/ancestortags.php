<?php

namespace AncestorTags;

/** @template T */
class Box
{
}

/** @template T */
interface Source
{
}

/** @template T */
interface Sink
{
}

class Plain
{
}

/** @extends Box<int> */
class Orphan
{
}

/** @extends Box<int> */
class Mismatched extends Plain
{
}

/** @extends Box<int> */
class Matched extends Box
{
}

/** @extends BOX<int> */
class Cased extends box
{
}

/** @implements Source<int> */
class Bare
{
}

/**
 * @implements Source<int>
 * @implements Sink<int>
 */
class Half implements Source
{
}

/** @implements Source<int> */
interface Wrong
{
}

/** @extends Source<int> */
interface Alone
{
}

/** @extends Source<int> */
interface Related extends Source
{
}

/** @extends Sink<int> */
interface Unrelated extends Source
{
}

/** @implements Source<int> */
enum Suit
{
    case Hearts;
}

/** @implements Source<int> */
enum Colour implements Source
{
    case Red;
}

/** @extends Box<int> */
trait Mixed
{
}

/** @phpstan-extends Box<int> */
class Prefixed
{
}

/** @template-extends Box<int> */
class Inherited
{
}

function anonymous(): object
{
    return new
    /** @extends Box<int> */
    class {
    };
}

/** @template T */
class Cell
{
    /** @phpstan-self-out self<int> */
    public static function reset(): void
    {
    }

    /** @phpstan-self-out self<int> */
    public function fill(): void
    {
    }

    /** @phpstan-assert-if-true int $value */
    public function number(mixed $value): int
    {
        return is_int($value) ? 1 : 0;
    }

    /** @phpstan-assert-if-false int $value */
    public function maybe(mixed $value): ?bool
    {
        return is_int($value) ? null : true;
    }

    /** @phpstan-assert-if-true int $value */
    public function truth(mixed $value): bool
    {
        return is_int($value);
    }

    /**
     * @phpstan-assert-if-true int $value
     * @phpstan-assert-if-false string $value
     */
    public function both(mixed $value): string
    {
        return is_int($value) ? 'a' : 'b';
    }

    /**
     * @phpstan-assert-if-true int $value
     * @return true
     */
    public function documented(mixed $value): bool
    {
        return true;
    }

    /** @phpstan-assert int $value */
    public function always(mixed $value): int
    {
        return is_int($value) ? $value : throw new \LogicException();
    }

    /** @phpstan-assert-if-true int $value */
    public function untyped(mixed $value)
    {
        return is_int($value);
    }

    /** @phpstan-assert-if-true int $value */
    public function anything(mixed $value): mixed
    {
        return is_int($value);
    }

    /** @phpstan-assert-if-true int $value */
    public function nothing(mixed $value): void
    {
    }
}

/** @phpstan-assert-if-true int $value */
function checks(mixed $value): int
{
    return is_int($value) ? 1 : 0;
}

/**
 * @phpstan-assert-if-true non-empty-string $value
 * @return ($value is '' ? false : bool)
 */
function conditional(string $value): bool
{
    return $value !== '' && random_int(0, 1) === 1;
}

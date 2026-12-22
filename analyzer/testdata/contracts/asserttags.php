<?php

namespace AssertTags;

class Holder
{
    public int $prop = 1;
    /** @var array{a?: int} */
    public array $shape = [];

    public function method(): ?int
    {
        return 1;
    }

    /** @phpstan-assert int $this->prop */
    public function already(): void
    {
    }

    /** @phpstan-assert string $this->prop */
    public function impossible(): void
    {
    }

    /** @phpstan-assert positive-int $this->prop */
    public function narrows(): void
    {
    }

    /** @phpstan-assert !null $this->method() */
    public function methodNotNull(): void
    {
    }

    /** @phpstan-assert !null $this->missing() */
    public function methodMissing(): void
    {
    }

    /** @phpstan-assert !null $this->missingProperty */
    public function propertyMissing(): void
    {
    }

    /** @phpstan-assert self $this */
    public function self(): void
    {
    }

    /** @phpstan-assert \Countable $this */
    public function countable(): void
    {
    }

    /** @phpstan-assert Holder $other->prop */
    public function other(Holder $other): void
    {
    }
}

/** @phpstan-assert int $value */
function same(int $value): void
{
}

/** @phpstan-assert !int $value */
function never(int $value): void
{
}

/** @phpstan-assert !string $value */
function neverString(int $value): void
{
}

/** @phpstan-assert string $value */
function impossible(int $value): void
{
}

/** @phpstan-assert-if-true string $value */
function impossibleIfTrue(int $value): bool
{
    return true;
}

/** @phpstan-assert-if-false int $value */
function alreadyIfFalse(int $value): bool
{
    return true;
}

/** @phpstan-assert int&string $value */
function unresolvable(mixed $value): void
{
}

/** @phpstan-assert Tr $value */
function assertsTrait(mixed $value): void
{
}

/** @phpstan-assert mixed $value */
function assertsMixed(mixed $value): void
{
}

/** @phpstan-assert =int $value */
function equality(int $value): void
{
}

trait Tr
{
}

/**
 * @template T
 * @param T $value
 * @phpstan-assert T $value
 */
function template(mixed $value): void
{
}

/**
 * @template T of object
 * @param class-string<T> $class
 * @phpstan-assert T $value
 */
function instance(string $class, mixed $value): void
{
}

/**
 * @template T of object
 * @param class-string<T> $class
 * @phpstan-assert T $value
 */
function instanceObject(string $class, object $value): void
{
}

/** @phpstan-assert non-empty-string $value */
function nonEmpty(string $value): void
{
}

/** @phpstan-assert list<int> $value */
function lists(array $value): void
{
}

/** @phpstan-assert array $value */
function arrays(array $value): void
{
}

/** @phpstan-assert iterable $value */
function iterables(array $value): void
{
}

/** @phpstan-assert !null $value */
function notNull(?int $value): void
{
}

/** @phpstan-assert !null $value */
function notNullAlready(int $value): void
{
}

/** @phpstan-assert int|string $value */
function wide(int $value): void
{
}

/**
 * @param int $value
 * @phpstan-assert int $value
 */
function documented($value): void
{
}

class ParentAsserts
{
    /** @phpstan-assert int $value */
    public function a(mixed $value): void
    {
    }

    /** @phpstan-assert int $value */
    public function b(mixed $value): void
    {
    }

    /** @phpstan-assert int $value */
    public function c(mixed $value): void
    {
    }

    /** @phpstan-assert-if-true int $value */
    public function d(mixed $value): bool
    {
        return is_int($value);
    }

    /** @phpstan-assert-if-true int $value */
    public function e(mixed $value): bool
    {
        return is_int($value);
    }

    /** @phpstan-assert-if-false int $value */
    public function f(mixed $value): bool
    {
        return is_int($value);
    }

    /** @phpstan-assert int $value */
    public function g(mixed $value, mixed $other): void
    {
    }

    /** @phpstan-assert-if-true int $value */
    public function h(mixed $value): bool
    {
        return is_int($value);
    }
}

class ChildAsserts extends ParentAsserts
{
    public function a(mixed $value): void
    {
    }

    /** @phpstan-assert string $value */
    public function b(mixed $value): void
    {
    }

    /** @phpstan-assert positive-int $value */
    public function c(mixed $value): void
    {
    }

    /** @phpstan-assert-if-false int $value */
    public function d(mixed $value): bool
    {
        return is_int($value);
    }

    /** @phpstan-assert int $value */
    public function e(mixed $value): bool
    {
        return is_int($value);
    }

    /** @phpstan-assert-if-false int|string $value */
    public function f(mixed $value): bool
    {
        return is_int($value);
    }

    /** @phpstan-assert int $another */
    public function g(mixed $renamed, mixed $another): void
    {
    }

    /** @phpstan-assert-if-true int $value */
    public function h(mixed $value): false
    {
        return false;
    }
}

interface AssertsInterface
{
    /** @phpstan-assert int $value */
    public function i(mixed $value): void;
}

class Implementing implements AssertsInterface
{
    /** @phpstan-assert int $other */
    public function i(mixed $value, mixed $other = 1): void
    {
    }
}

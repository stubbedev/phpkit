<?php

namespace MoreAsserts;

class Hooked
{
    /** @phpstan-assert int $x */
    public int $plain = 1;

    /** @var mixed */
    public mixed $hooked {
        /** @phpstan-assert !null $this->plain */
        get => 1;
        /** @phpstan-assert int $value */
        set {
            echo 1;
        }
    }

    /** @phpstan-assert int $x */
    public const X = 1;
}

/**
 * @template T
 */
abstract class Generic
{
    /** @phpstan-assert T $value */
    public function a(mixed $value): void
    {
    }

    /** @phpstan-assert-if-true T $value */
    abstract public function b(mixed $value): bool;

    /** @phpstan-assert !null $value */
    abstract public function c(mixed $value): void;

    /** @phpstan-assert =int $value */
    abstract public function d(mixed $value): void;

    /** @phpstan-assert-if-true =int $value */
    abstract public function e(mixed $value): bool;

    /** @phpstan-assert !null $this->x() */
    abstract public function f(): void;

    /** @phpstan-assert int $value */
    public static function g(mixed $value): void
    {
    }

    /** @phpstan-assert int $value */
    public function h(int|string $value): void
    {
    }

    public function x(): ?int
    {
        return 1;
    }
}

/**
 * @extends Generic<int>
 */
abstract class Concrete extends Generic
{
    /** @phpstan-assert int $value */
    public function a(mixed $value): void
    {
    }

    /** @phpstan-assert-if-true string $value */
    abstract public function b(mixed $value): bool;

    /** @phpstan-assert !int $value */
    abstract public function c(mixed $value): void;

    /** @phpstan-assert string $value */
    abstract public function d(mixed $value): void;

    /** @phpstan-assert-if-false int $value */
    abstract public function e(mixed $value): bool;

    /** @phpstan-assert string $this->y */
    abstract public function f(): void;

    /** @phpstan-assert string $value */
    public static function g(mixed $value): void
    {
    }

    /** @phpstan-assert !string $value */
    public function h(int|string $value): void
    {
    }
}

abstract class Third extends Concrete
{
    /** @phpstan-assert !int $value */
    public function a(mixed $value): void
    {
    }
}

final class Fin
{
    /** @phpstan-assert \Countable $this */
    public function a(): void
    {
    }

    /**
     * @param array{a: int, b?: string} $x
     * @phpstan-assert array{a: int, b: string} $x
     */
    public function b(array $x): void
    {
    }

    /** @phpstan-assert !false $x */
    public function c(string|false $x): void
    {
    }

    /** @phpstan-assert true $x */
    public function d(bool $x): void
    {
    }

    /** @phpstan-assert Fin $x */
    public function e(\Countable $x): void
    {
    }

    /** @phpstan-assert Fin $x */
    public function f(\stdClass $x): void
    {
    }

    /** @phpstan-assert class-string $x */
    public function g(string $x): void
    {
    }

    /** @phpstan-assert int $x */
    public function h($x): void
    {
    }

    /** @phpstan-assert callable $x */
    public function i(string $x): void
    {
    }

    /** @phpstan-assert MissingClass $x */
    public function j(object $x): void
    {
    }

    /** @phpstan-assert non-empty-array $x */
    public function k(array $x): void
    {
    }

    /** @phpstan-assert !empty $x */
    public function l(array $x): void
    {
    }

    /** @phpstan-assert int $x */
    public function m(int ...$x): void
    {
    }

    /** @phpstan-assert int $x */
    public function n(float $x): void
    {
    }

    /** @phpstan-assert !=string $x */
    public function o(string $x): void
    {
    }

    /**
     * @template T of int
     * @param T $x
     * @phpstan-assert int $x
     */
    public function p(int $x): void
    {
    }

    /**
     * @template T of int
     * @param T $x
     * @phpstan-assert string $x
     */
    public function q(int $x): void
    {
    }

    /** @phpstan-assert \DateTime $x */
    public function r(\DateTimeInterface $x): void
    {
    }

    /** @phpstan-assert \DateTimeInterface $x */
    public function s(\DateTime $x): void
    {
    }

    /** @phpstan-assert iterable<int> $x */
    public function t(iterable $x): void
    {
    }

    /** @phpstan-assert array<int> $x */
    public function u(array $x): void
    {
    }

    /** @phpstan-assert self $x */
    public function v(object $x = null): void
    {
    }

    /** @phpstan-assert self::* $x */
    public function w(int $x): void
    {
    }

    /** @phpstan-assert numeric-string $x */
    public function y(int|string $x): void
    {
    }
}

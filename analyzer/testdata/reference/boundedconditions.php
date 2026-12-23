<?php

namespace Boundedconditions;

final class Nothing
{
}

function show(Nothing $type): void
{
}

/** @template T of \BackedEnum */
class A
{
    /** @param class-string<T>|list<T> $cases */
    public function __construct(string|array $cases)
    {
        if (is_string($cases)) {
            return;
        }
        foreach ($cases as $case) {
            if (!$case instanceof \BackedEnum) {
                throw new \Exception('x');
            }
        }
    }

    /** @param T $x */
    public function b($x): void
    {
        if ($x instanceof \BackedEnum) {
            echo 1;
        }
        if ($x === null) {
            echo 1;
        }
        if (is_object($x)) {
            echo 1;
        }
        if (is_int($x)) {
            echo 1;
        }
    }
}

/** @template K of array-key */
class B
{
    /** @param K $o */
    public function a(mixed $o): void
    {
        if ($o === null) {
            echo 1;
        }
        if ($o === false) {
            echo 1;
        }
        if ($o === 'x') {
            echo 1;
        }
        if (is_int($o) || is_string($o)) {
            echo 1;
        }
        if (is_scalar($o)) {
            echo 1;
        }
        if ($o == null) {
            echo 1;
        }
    }
}

class C
{
    /**
     * @template TDefault of string|int|float|bool|null
     * @param TDefault $default
     */
    public function get(string $key, mixed $default = null): void
    {
        if (null !== $default && !\is_scalar($default) && !$default instanceof \Stringable) {
            throw new \InvalidArgumentException('x');
        }
    }

    private static function f(mixed $value, string $fallback): string
    {
        try {
            return (string) $value;
        } catch (\Throwable) {
            return $fallback;
        }
    }

    private function g(int $value, string $fallback): string
    {
        try {
            return (string) $value;
        } catch (\Exception) {
            return $fallback;
        }
    }

    public function h(self $o): void
    {
        $o->{__FUNCTION__}($o);
        $o->{'h'}($o);
        $this->{__METHOD__}($o);
        echo self::f(1, 'x'), $this->g(1, 'x');
    }
}

<?php

namespace Dynamicstatics;

abstract class A
{
    final public function __construct(protected string $s = '')
    {
    }

    /** @param array<mixed> $l */
    public static function make(bool $b, array $l): bool
    {
        $method = $b ? 'one' : 'two';
        foreach ($l as $v) {
            if (self::$method('a', $v)) {
                return true;
            }
        }
        $other = $b ? 'one' : 'three';
        self::$other('a', 'b');

        return self::$method('a', 'b');
    }

    public static function one(string $a, string $b): bool
    {
        return $a === $b;
    }

    public static function two(string $a, int $b): bool
    {
        return $a === (string) $b;
    }

    public static function create(): static
    {
        return new static('');
    }

    public function again(): static
    {
        return new static($this->s);
    }

    /** @param array<string, mixed> $options */
    public static function build(array $options, mixed $class): object
    {
        if ($class) {
            return new $class();
        }

        return new $options['class']();
    }

    /** @param class-string $name */
    public static function named(string $name, string $other): object
    {
        return $other === '' ? new $name() : new $other();
    }
}

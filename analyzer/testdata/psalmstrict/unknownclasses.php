<?php

namespace UnknownClasses;

interface Made
{
    public static function of(): self;
}

final class Classes
{
    /** @param class-string $name */
    public function created(string $name): object
    {
        return new $name();
    }

    /** @param class-string $name */
    public function called(string $name): void
    {
        $name::of();
    }

    /** @param class-string $name */
    public function asked(string $name): void
    {
        if (method_exists($name, 'of')) {
            $name::of();
        }
    }

    /** @param class-string|null $name */
    public function perhaps(?string $name): ?object
    {
        return null === $name ? null : new $name();
    }

    /**
     * @template T of object
     * @param class-string<T> $name
     * @return T
     */
    public function template(string $name): object
    {
        return new $name();
    }

    /** @param class-string<\DateTimeInterface> $name */
    public function bounded(string $name): \DateTimeInterface
    {
        return new $name();
    }

    /** @param class-string<Made> $name */
    public function boundedCall(string $name): Made
    {
        return $name::of();
    }

    public function narrowed(string $name): ?object
    {
        return is_a($name, Made::class, true) ? $name::of() : null;
    }

    public function plain(string $name): object
    {
        return new $name();
    }

    public function existing(string $name): ?object
    {
        return class_exists($name) ? new $name() : null;
    }

    public function literal(): object
    {
        $name = \ArrayObject::class;

        return new $name();
    }

    public function object(object $value): object
    {
        return new $value();
    }

    public function unknown(mixed $value): object
    {
        return new $value();
    }
}

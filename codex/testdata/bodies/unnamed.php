<?php

namespace Bodies;

class Unnamed
{
    private array $items = [];

    private $a;

    public function closureProperty(string $name): \Closure
    {
        return function () use ($name): void {
            $this->$name = null;
        };
    }

    public function closureCall(string $name): \Closure
    {
        return fn () => $this->$name();
    }

    public function closureStaticCall(string $name): \Closure
    {
        return fn () => static::$name();
    }

    public function nested(string $name): \Closure
    {
        return fn () => function () use ($name): void {
            unset($this->{$name});
        };
    }

    public function closureInclude(string $file): \Closure
    {
        return fn () => include $file;
    }

    public function closureReference(): \Closure
    {
        return fn () => function &(): array {
            return $this->items;
        };
    }

    public function closureNamed(): \Closure
    {
        return function (): void {
            $this->a = null;
            $this->closureNamed();
        };
    }

    public function property(string $name): void
    {
        $this->$name = null;
    }
}

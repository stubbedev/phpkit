<?php

namespace DynamicMembers;

final class Reads
{
    public function called(mixed $value, string $name): void
    {
        $value->$name();
        $value?->$name(1);
        $value->{$name . 'Later'}();
    }

    public function read(mixed $value, string $name): void
    {
        echo gettype($value->$name);
        echo gettype($value->$name->$name);
    }

    public function written(mixed $value, string $name): void
    {
        $value->$name = 1;
        $value->$name[] = 1;
        unset($value->$name);
    }

    public function asked(mixed $value, string $name): bool
    {
        return isset($value->$name);
    }

    public function open(object $value, string $name): void
    {
        $value->$name();
        echo gettype($value->$name);
    }

    public function own(string $name): void
    {
        $this->$name();
        echo gettype($this->$name);
    }

    public function known(\ArrayObject $value, string $name): void
    {
        $value->$name();
        echo gettype($value->$name);
    }

    public function guarded(mixed $value, string $name): void
    {
        if (is_object($value) && method_exists($value, $name)) {
            $value->$name();
        }
    }

    public function guardedOther(mixed $value, string $name, string $other): void
    {
        if (is_object($value) && method_exists($value, $name)) {
            $value->$other();
        }
    }

    public function guardedMixed(mixed $value, string $name): void
    {
        if (method_exists($value, $name)) {
            $value->$name();
        }
    }

    public function guardedRenamed(object $value, string $name, string $other): void
    {
        if (method_exists($value, $name)) {
            $name = $other;
            $value->$name();
        }
    }

    public function found(mixed $value, string $name): string
    {
        if (!property_exists($value, $name) && !isset($value->$name)) {
            return '';
        }
        return gettype($value->$name);
    }

    public function foundInObject(object $value, string $name): string
    {
        return property_exists($value, $name) ? gettype($value->$name) : '';
    }
}

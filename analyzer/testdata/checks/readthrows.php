<?php

namespace Checks\ReadThrows;

final class CastException extends \RuntimeException
{
}

final class Caster
{
    public int $unset;

    public function __construct(private string $role)
    {
    }

    /** @throws \JsonException */
    public function cast(callable $caster): void
    {
        try {
            $caster();
        } catch (\Throwable $e) {
            throw new CastException("Unable to cast {$this->role}", 0, $e);
        }
    }

    public function uninitialized(): int
    {
        try {
            return $this->unset;
        } catch (\Error) {
            return 0;
        }
    }
}

final class Magic
{
    /** @throws \JsonException */
    public function __get(string $name): string
    {
        throw new \JsonException($name);
    }
}

final class Hooked
{
    public string $name {
        get => throw new \JsonException('hooked');
    }
}

class Open
{
    public string $name = '';
}

final class Closed
{
    public string $name = '';
}

function magic(Magic $object): string
{
    try {
        return $object->name;
    } catch (\JsonException $e) {
        return $e->getMessage();
    }
}

function hooked(Hooked $object): string
{
    try {
        return $object->name;
    } catch (\JsonException $e) {
        return $e->getMessage();
    }
}

function open(Open $object): string
{
    try {
        return $object->name;
    } catch (\JsonException $e) {
        return $e->getMessage();
    }
}

function closed(Closed $object): string
{
    try {
        return $object->name;
    } catch (\JsonException $e) {
        return $e->getMessage();
    }
}

$hooks = new class extends Open {
    public string $name {
        get => throw new \JsonException('below');
    }
};
print(implode(' ', [(new Caster('a'))->uninitialized(), magic(new Magic()), hooked(new Hooked()), open($hooks), closed(new Closed())]));

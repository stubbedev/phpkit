<?php

namespace Twins;

abstract class Tool
{
    /** @return array<string, mixed> */
    public function toArray(): array
    {
        return ['schema' => $this->schema(), 'name' => static::class];
    }

    public function schema(): array
    {
        return [];
    }

    public function magic(string $name): mixed
    {
        return $name;
    }
}

function onlyThird(Third $third): string
{
    return $third->label();
}

function anyTool(Tool $tool): Tool
{
    return $tool;
}

/**
 * @template T of object
 * @param T $object
 * @return T
 */
function same(object $object): object
{
    return $object;
}

final class Registry
{
    public ?Fifth $last = null;

    public function last(): ?Fifth
    {
        return $this->last;
    }
}

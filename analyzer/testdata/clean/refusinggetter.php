<?php

namespace Clean\RefusingGetter;

final class Streamed
{
    /** @param array<string, callable> $methods */
    public function __construct(array $methods)
    {
        foreach ($methods as $name => $method) {
            $this->{'_fn_' . $name} = $method;
        }
    }

    public function __get(string $name): void
    {
        throw new \BadMethodCallException($name . '() is not implemented');
    }

    public function size(): ?int
    {
        /** @var ?int $size */
        $size = ($this->_fn_size)();

        return $size;
    }

    public function close(): void
    {
        ($this->_fn_close)();
    }
}

final class Settings
{
    /** @var array<string, int> */
    private array $values = [];

    public function __get(string $name): ?int
    {
        return $this->values[$name] ?? null;
    }

    public function __set(string $name, int $value): void
    {
        $this->values[$name] = $value;
    }

    public function __isset(string $name): bool
    {
        return isset($this->values[$name]);
    }
}

function width(Settings $settings): int
{
    return $settings->width ?? 80;
}

function height(Settings $settings): int
{
    if ($settings->height === null) {
        $settings->height = 25;
    }

    return $settings->height ?? 0;
}

function area(Settings $settings): int
{
    $width = $settings->width;
    $height = $settings->height;

    return $width === null || $height === null ? 0 : $width * $height;
}

function named(Settings $settings, string $name): string
{
    return isset($settings->$name) ? $name . '=' . (string) $settings->$name : $name;
}

/** @return list<int> */
function both(Settings $settings): array
{
    $found = [];
    foreach (['width', 'height'] as $name) {
        $value = $settings->$name;
        if ($value !== null) {
            $found[] = $value;
        }
    }

    return $found;
}

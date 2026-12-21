<?php

class NarrowedOffsets
{
    /** @var array<string, ?string> */
    private array $headers = [];

    /** @param array{iv?: mixed, value?: mixed} $payload */
    public function loopedShape(array $payload): bool
    {
        foreach (['iv', 'value'] as $item) {
            if (! isset($payload[$item]) || ! is_string($payload[$item])) {
                return false;
            }
        }

        return strlen($payload['iv']) === 3;
    }

    /** @param array<string, mixed> $payload */
    public function loopedArray(array $payload): bool
    {
        foreach (['iv', 'value'] as $item) {
            if (! isset($payload[$item]) || ! is_string($payload[$item])) {
                return false;
            }
        }

        return strlen($payload['iv']) === strlen($payload['value']);
    }

    /** @param array{a?: ?int, n?: array{x?: ?int}} $shape */
    public function shape(array $shape): void
    {
        if (isset($shape['n']['x'])) { $copy = $shape; }
        if (isset($shape['a'])) { $copy = $shape; }
        if (isset($shape['a']) && $shape['a'] > 1) { $copy = $shape; }
    }

    public function forgotten(): void
    {
        $name = 'x';
        if (isset($this->headers[$name])) {
            $read = $this->headers['x'];
            $this->headers['x'] = null;
            $read = $this->headers[$name];
        }
    }

    /** @param array<string, ?string> $rows */
    public function rewritten(array $rows): void
    {
        $name = 'x';
        if (isset($rows['x'])) {
            $read = $rows[$name];
            $rows[$name] = null;
            $read = $rows['x'];
            $name = 'y';
            $read = $rows[$name];
        }
    }
}

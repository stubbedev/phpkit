<?php

final class FrameAccess implements \ArrayAccess
{
    public function __construct(private array $held) {}

    public function offsetExists(mixed $offset): bool
    {
        return isset($this->held[$offset]);
    }

    public function offsetGet(mixed $offset): mixed
    {
        return $this->held[$offset];
    }

    public function offsetSet(mixed $offset, mixed $value): void
    {
        $this->held[$offset] = $value;
    }

    public function offsetUnset(mixed $offset): void
    {
        unset($this->held[$offset]);
    }
}

return array_all(
    [null, true, 0, 1.5, 'params', [], ['params' => [1]], ['params' => 1, 'args' => 2], new FrameAccess(['params' => [1]]), STDIN],
    static function (mixed $frame): bool {
        if (isset($frame['params']) && !isset($frame['args'])) {
            $frame['args'] = $frame['params'];
            unset($frame['params']);

            return !isset($frame['params']) && isset($frame['args']);
        }

        return true;
    },
);

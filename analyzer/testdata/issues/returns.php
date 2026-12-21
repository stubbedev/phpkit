<?php

namespace App\Returns;

class Log
{
    public function write(string $line): void
    {
    }

    public function forward(string $line): void
    {
        return $this->write($line);
    }

    public function count(): int
    {
        return;
    }

    /**
     * @template TDefault
     * @param TDefault $default
     * @return TDefault
     */
    public function fallback(mixed $default)
    {
        if ($default === null) {
            return;
        }
        return $default;
    }

    public function stop(): never
    {
        return;
    }

    public function used(bool $flag): void
    {
        $result = $this->write('a');
        $flag ? $this->write('b') : $this->write('c');
        match ($flag) {
            true => $this->write('d'),
            false => $this->write('e'),
        };
        @$this->write('f');
        $this->each(function (string $line): void {
            $this->write($line);
        });
        $this->each(fn (string $line) => $this->write($line));
    }

    /** @param callable(string): void $callback */
    public function each(callable $callback): void
    {
    }
}

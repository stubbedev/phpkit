<?php

namespace RefusedGenerators;

interface Printer
{
    /** @param array<mixed> $lines */
    public function print(array $lines): void;

    public function text(string $line): void;

    /** @param iterable<mixed> $lines */
    public function each(iterable $lines): void;
}

final class Runner
{
    /** @var mixed */
    public $lines;

    public function __construct(private readonly Printer $printer) {}

    /** @param array<mixed>|string|null $lines */
    public function filled(array|string|null $lines): bool
    {
        $lines ??= $this->lines;
        $many = is_iterable($lines);
        if ($many) {
            $this->printer->print($lines);
        }
        return $many;
    }

    /** @param array<mixed>|null $lines */
    public function text(?array $lines): bool
    {
        $lines ??= $this->lines;
        $many = is_iterable($lines);
        if ($many) {
            $this->printer->text($lines);
        }
        return $many;
    }

    /** @param array<mixed>|null $lines */
    public function each(?array $lines): bool
    {
        $lines ??= $this->lines;
        $many = is_iterable($lines);
        if ($many) {
            $this->printer->each($lines);
        }
        return $many;
    }

    public function ofItems(): bool
    {
        $lines = [$this->made()];
        $this->printer->print($lines);
        foreach ($lines[0] as $line) {
            return $line === 1;
        }
        return false;
    }

    /** @return \Generator<int, int> */
    private function made(): \Generator
    {
        yield 1;
    }
}

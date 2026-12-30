<?php

declare(strict_types=1);

namespace App;

final class Expressions
{
    /** @var list<string> */
    private array $log = [];

    public function __construct(private int $base)
    {
    }

    public function sum(int $a, int $b): int
    {
        $sum = $this->base + $a * $b;

        return $sum + strlen('four') - ($a + $b);
    }

    public function order(): string
    {
        $text = $this->note('one') . $this->note('two');
        $this->show($this->note('three'), $this->note('four'));
        $i = 1;
        $list = [$i++, $i + 1, $i];

        return $text . implode(',', $this->log) . implode(',', $list);
    }

    private function note(string $word): string
    {
        $this->log[] = $word;

        return $word . count($this->log);
    }

    private function show(string $a, string $b): void
    {
        $this->log[] = $a . '-' . $b;
    }

    public function conditional(?string $value): string
    {
        $length = $value === null ? 0 : strlen($value);
        if ($value !== null && strlen($value) > 0) {
            return trim($value) . $length;
        }

        return $value ?? strtoupper('none') . $length;
    }

    /**
     * @param list<int> $numbers
     * @return list<int>
     */
    public function closures(array $numbers): array
    {
        $by = $this->base;
        $times = array_map(function (int $n) use ($by): int {
            return $n * $by;
        }, $numbers);
        $plus = array_map(static function (int $n): int {
            return $n + 1;
        }, $times);

        return array_map(fn (int $n): int => $n - $this->base, $plus);
    }

    /**
     * @param list<int> $numbers
     */
    public function sorted(array $numbers): string
    {
        sort($numbers);
        $first = $numbers[0] ?? 0;
        $text = 'first ' . $first;

        return $text;
    }

    public function described(string $name): string
    {
        $prefix = 'the ';
        $suffix = ' one';

        return $this->wrapped($prefix . $name) . $this->plain($name) . $this->plain('z') . $suffix;
    }

    private function wrapped(string $text): string
    {
        return '[' . $text . ']';
    }

    private function plain(string $text): string
    {
        return $text . $this->base;
    }

    public function quoted(): string
    {
        $name = 'x';

        return "a $name b" . 'it is' . PHP_EOL;
    }
}

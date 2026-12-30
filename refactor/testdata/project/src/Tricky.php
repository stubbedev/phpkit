<?php

declare(strict_types=1);

namespace App;

class Tricky
{
    /** @var list<string> */
    public array $log = [];

    private int $count = 0;

    /**
     * @return list<mixed>
     */
    public function all(): array
    {
        $words = ['b', 'a'];
        $found = 0;

        return [
            $this->referred($words),
            $words,
            $this->filled($found),
            $found,
            $this->guarded(null),
            $this->guarded($this),
            $this->looped(5),
            $this->counted() - $this->counted(),
            $this->nested(['x' => ['y' => 3]]),
            $this->generated(),
            $this->caught(0),
            $this->caught(2),
            $this->text(3),
            $this->swapped(1, 2),
            $this->captured(4),
            $this->loose('1'),
            $this->loose('01'),
            $this->shared(),
            $this->compacted(),
            $this->multi(),
            $this->maybe(false),
            $this->maybe(true),
            $this->floats(3),
            $this->piped(' a '),
            $this->either(true, false),
            $this->either(true, true),
            $this->reserved(),
            $this->told(),
            $this->others(new \stdClass()),
        ];
    }

    /**
     * @param list<string> $words
     */
    private function referred(array &$words): string
    {
        sort($words);
        $words[] = 'c';
        $last = end($words);

        return $last . implode('', $words);
    }

    private function filled(int &$found): int
    {
        $matches = [];
        $found = preg_match('/(\d)(\d)/', 'a12', $matches);
        $first = $matches[1] ?? '';

        return $found + (int) $first;
    }

    private function guarded(?self $other): int
    {
        $count = $other?->counted() ?? -1;
        if ($other === null || $other->counted() > 100) {
            return $count;
        }
        $next = $other->counted() + $other->counted();

        return $next + ($count > 0 ? $this->counted() : 0);
    }

    private function counted(): int
    {
        return ++$this->count;
    }

    private function looped(int $most): string
    {
        $text = '';
        for ($i = 0; $i < $most; $i++) {
            if ($i === 1) {
                continue;
            }
            $square = $i * $i;
            if ($square > 10) {
                break;
            }
            $text .= $square;
        }
        while ($most > 0) {
            $most--;
            $text .= $most;
        }

        return $text;
    }

    /**
     * @param array<string, array<string, int>> $map
     */
    private function nested(array $map): int
    {
        $map['x']['z'] = 4;
        $inner = $map['x'];
        $inner['y'] = 5;
        ['y' => $y, 'z' => $z] = $map['x'];

        return $y * 10 + $z + count($inner);
    }

    private function generated(): string
    {
        $numbers = function (int $to): \Generator {
            for ($i = 0; $i < $to; $i++) {
                $got = yield $i;
                $this->log[] = 'yield ' . $i . var_export($got, true);
            }
        };

        return implode(',', iterator_to_array($numbers(2)));
    }

    private function caught(int $by): string
    {
        $text = 'start';
        try {
            $result = intdiv(10, $by);
            $text = 'got ' . $result;
        } catch (\DivisionByZeroError $error) {
            $text .= ' ' . $error->getMessage();
        } finally {
            $this->log[] = $text;
        }

        return $text;
    }

    private function text(int $n): string
    {
        $word = 'w' . $n;
        $more = "{$word}s and $word";
        $long = <<<TEXT
            $more
              kept
            TEXT;

        return $long . $n;
    }

    private function swapped(int $a, int $b): string
    {
        [$a, $b] = [$b, $a];
        $old = $a;
        $a = 9;

        return $old . $a . $b;
    }

    private function captured(int $n): int
    {
        $total = 0;
        $add = function (int $by) use (&$total, $n): void {
            $total += $by * $n;
        };
        $add(2);
        $before = $total;
        $add(3);
        $twice = function () use ($n): int {
            return $n * 2;
        };
        $n = 100;

        return $total + $before + $twice() + $n;
    }

    private function loose(string $value): string
    {
        switch ($value) {
            case '1':
                return 'one';
            default:
                return 'other';
        }
    }

    private function shared(): int
    {
        $a = 1;
        $b = &$a;
        $c = $a + 1;
        $b = 5;

        return $a + $c;
    }

    private function compacted(): string
    {
        $left = 'l';
        $right = 'r';

        return implode('', compact('left', 'right'));
    }

    private function multi(): int
    {
        $x = $y = 3;
        $z = $x;
        $x = 4;
        $sum = $x + ($x = 5) + $x;

        return $sum + $y + $z;
    }

    private function maybe(bool $set): string
    {
        if ($set) {
            $value = 'set';
        }
        $text = $value ?? 'none';

        return $text . (isset($value) ? 'yes' : 'no');
    }

    private function floats(float $n): string
    {
        return var_export($this->half($n), true) . var_export($this->whole(4), true);
    }

    private function half(float $n): float
    {
        return $n;
    }

    private function whole(float $n): float
    {
        return $n;
    }

    private function piped(string $text): string
    {
        $short = $text |> trim(...);
        $long = $text |> (fn (string $t): string => $t . $short);

        return $long;
    }

    public function either(bool $one, bool $other): string
    {
        $both = $this->differ($one, $other);
        if ($one xor $other) {
            $both = !$both;
        }

        return $both ? 'yes' : 'no';
    }

    private function differ(bool $one, bool $other): bool
    {
        return $one xor $other;
    }

    public function reserved(): string
    {
        $kinds = [];
        foreach (['class', 'trait'] as $kind) {
            foreach ([1, 2] as $n) {
                if ($kind === 'trait') {
                    continue 2;
                }
                $kinds[] = $kind . $n;
            }
        }

        return implode(',', $kinds);
    }

    public function told(): string
    {
        return "of {$this->pair('a')[0]}" . $this->called(null);
    }

    /** @return list<string> */
    private function pair(string $first): array
    {
        return [$first, 'b'];
    }

    /** @param static|callable|null $call */
    private function called($call): string
    {
        return get_debug_type($call);
    }

    public function others(object $any): int
    {
        $left = [];
        foreach ([$any] as $one) {
            if (!$one instanceof self) {
                $left[] = $one;
            }
        }

        return count($left);
    }
}

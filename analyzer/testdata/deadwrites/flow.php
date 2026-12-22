<?php

declare(strict_types=1);

namespace DeadWrites;

final class Guard
{
    public function __destruct()
    {
        echo 'released';
    }
}

final class Flow
{
    public function value(): int
    {
        return 1;
    }

    public function stop(): never
    {
        exit(1);
    }

    public function straight(): int
    {
        $x = 1;
        $x = 2;
        echo $x;
        $x = 3;

        return 4;
    }

    public function branches(bool $b): int
    {
        $kept = 1;
        if ($b) {
            $kept = 2;
        }
        $lost = 1;
        if ($b) {
            $lost = 2;
        } else {
            $lost = 3;
        }
        if ($b) {
            $lost = 4;
            $this->stop();
        }

        return $kept + $lost;
    }

    public function compound(): void
    {
        $text = '';
        $text .= 'a';
        $text .= 'b';
    }

    /** @param list<int> $list */
    public function loops(array $list, int $n): int
    {
        $last = 0;
        foreach ($list as $item) {
            echo $last;
            $last = $item;
        }
        $total = 0;
        foreach ($list as $item) {
            $total = $item;
        }
        $total = 5;
        while ($n > 0) {
            $n--;
            $half = $n;
            if ($half > 4) {
                $half = 1;
                break;
            }
            echo $half;
        }
        $again = 1;
        do {
            $again = $this->value();
        } while ($again > 2);
        for ($i = 0; $i < 3; $i++) {
            $step = $i;
            echo $step;
            $step = 2;
        }

        return $total;
    }

    public function switches(int $k): int
    {
        switch ($k) {
            case 1:
                $x = 1;
            case 2:
                $x = 2;
                break;
            default:
                $x = 4;
        }
        switch ($k) {
            case 1:
                $y = 1;
                break;
        }
        $y = 2;
        $z = 0;
        $z = match (true) {
            $k > 1 => 1,
            default => 4,
        };

        return $x + $y + $z;
    }

    public function exceptions(): int
    {
        try {
            $x = 1;
            $this->value();
            $x = 2;
            $this->value();
        } catch (\Exception $e) {
            return $x;
        }
        $y = 1;
        try {
            return $y;
        } finally {
            $y = 2;
        }
    }

    public function destructured(): int
    {
        [$a, $b] = [1, 2];
        echo $a;
        [$a, $b] = [3, 4];

        return $b;
    }

    /** @return array<string, int> */
    public function offsets(): array
    {
        $a = ['x' => 0];
        echo $a['x'];
        $a['x'] = 1;
        $a['x'] = 2;
        $b = [];
        $b['x'] = $this->value();
        echo $b['x'];
        $b['x'] = $this->value();
        $c = [];
        $c[] = 1;
        echo count($c);
        $c[] = 2;

        return $a;
    }

    /** @param \ArrayObject<string, int> $object */
    public function objectOffsets(\ArrayObject $object): void
    {
        $alias = $object;
        $alias['x'] = 1;
        $alias['x'] = 2;
    }

    public function captured(): callable
    {
        $x = 1;
        $f = function () use ($x): int {
            $y = 1;
            echo $y;
            $y = 2;

            return $x;
        };
        $x = 2;
        $g = fn (int $z): int => $z = $x;
        $z = 1;
        echo $z;
        $z = 2;
        $g(1);

        return $f;
    }

    public function references(int &$out): void
    {
        $out = 1;
        $out = 2;
        $matched = [];
        preg_match('/a/', 'a', $matched);
        $matched = [];
        $alias = &$matched;
        $alias = [1];
        $count = 0;
        $counting = function () use (&$count): void {
            $count = 1;
        };
        $counting();
        $count = 2;
        static $calls = 0;
        $calls = 1;
        global $shared;
        $shared = 1;
    }

    public function guarded(): void
    {
        $guard = new Guard();
        echo 'held';
        $guard = null;
        echo $guard;
        $guard = 1;
    }

    /** @return array<string, int> */
    public function compacted(): array
    {
        $x = 1;
        $y = 2;
        $x = 3;

        return compact('x', 'y');
    }

    public function dynamic(string $name): int
    {
        $x = 1;
        $x = 2;

        return $$name;
    }

    public function ignored(): int
    {
        $_x = 1;
        $_x = 2;

        return $_x;
    }

    public function jumps(int $n): int
    {
        $x = 1;
        again:
        $x = 2;
        if ($n-- > 0) {
            goto again;
        }

        return $x;
    }
}

/** @param array<string, mixed> $values */
function extracted(array $values): void
{
    $x = 1;
    extract($values);
    $x = 2;
    echo $x;
    $x = 3;
}

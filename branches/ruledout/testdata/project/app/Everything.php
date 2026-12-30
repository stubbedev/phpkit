<?php

namespace App;

enum Side
{
    case Left;
    case Right;
}

final class Everything
{
    public function conditions(int $n, ?string $name, array $given): string
    {
        if ($n === 'one') {
            $n = 2;
        }
        $length = is_int($n) ? 1 : 2;
        $both = $n > 1 && is_int($n) || $name === 'x';
        $known = 'text' ?? 'other';
        $none = null ?? 'other';
        $set = isset($n, $given['key']);
        $called = $this?->conditions($n, $name, $given);
        $maybe = $name?->nothing;

        return $known . $none . $length . $both . $set . $called . $maybe;
    }

    public function matches(Side $side, bool $flag, int $n): int
    {
        $all = match ($side) {
            Side::Left => 1,
            Side::Right => 2,
        };
        $spare = match ($flag) {
            true => 1,
            false => 2,
            default => 3,
        };
        $open = match ($n) {
            1 => 1,
            'one' => 2,
        };

        return $all + $spare + $open;
    }

    public function cases(Side $side, int $n): int
    {
        switch ($side) {
            case Side::Left:
                $n++;
                break;
            case Side::Right:
                $n--;
                break;
            default:
                $n = 0;
        }
        switch ($n) {
            case 1:
                return 1;
            default:
                return 2;
            case 3:
                return 3;
        }
    }

    public function after(int $n): int
    {
        switch ($n) {
            default:
                $n = 2;
                break;
            case 1:
                $n = 1;
        }
        if ($n === 1) {
            return 1;
        }

        return 2;
    }

    public function loops(array $given, int $n): int
    {
        foreach ([1, 2] as $two) {
            $n += $two;
        }
        foreach ([] as $none) {
            $n += $none;
        }
        foreach ([1] as $one) {
            $n += $one;
        }
        foreach ($given as $first) {
            return $first;
        }
        for ($i = 0; $i < 3; $i++) {
            $n += $i;
        }
        while (false) {
            $n++;
        }
        while (true) {
            if ($n > 10) {
                break;
            }
            $n++;
        }
        do {
            $n--;
        } while (false);

        return $n;
    }

    public function gone(int $n): int
    {
        return $n;
        if ($n > 1) {
            return 2;
        }
    }

    public function caught(int $n): int
    {
        try {
            $n = intdiv(1, $n);
        } catch (\DivisionByZeroError) {
            $n = 1;
        } finally {
            $n++;
        }

        return $n;
    }
}

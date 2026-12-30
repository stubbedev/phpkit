<?php

declare(strict_types=1);

namespace App;

use App\Models\Level;

class Statements
{
    /**
     * @param list<int> $numbers
     */
    public function total(array $numbers): string
    {
        $sum = 0;
        $most = 0;
        foreach ($numbers as $number) {
            $sum += $number;
            if ($number > $most) {
                $most = $number;
            }
        }
        $text = 'sum ' . $sum;
        $text .= ' most ' . $most;

        return $text;
    }

    /**
     * @param array<string, int> $map
     */
    public function first(array $map): string
    {
        ksort($map);
        foreach ($map as $key => $value) {
            if ($value > 0) {
                break;
            }
        }
        $keys = array_keys($map);
        $found = $keys[0] ?? 'none';

        return $found . count($map);
    }

    public function early(int $n): string
    {
        if ($n < 0) {
            return 'negative';
        }
        $half = intdiv($n, 2);
        $rest = $n % 2;

        return $half . ' and ' . $rest;
    }

    public function level(Level $level): string
    {
        switch ($level) {
            case Level::Low:
                return 'low';
            case Level::Middle:
            case Level::High:
                return 'more';
            default:
                throw new \LogicException('none');
        }
    }

    public function code(int $code): string
    {
        switch ($code) {
            case 1:
                $text = 'one';
                break;
            case 2:
            case 3:
                $text = 'few';
                break;
            default:
                $text = 'many';
        }

        return $text;
    }

    public function word(string $word): int
    {
        switch ($word) {
            case 'one':
                return 1;
            case '10':
                return 10;
            default:
                return 0;
        }
    }

    public static function doubled(int $n): int
    {
        $twice = $n * 2;
        $more = $twice + 1;

        return $more;
    }
}

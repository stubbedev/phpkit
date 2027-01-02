<?php

declare(strict_types=1);

namespace App;

class Conditions
{
    private int $calls = 0;

    /** @var array<string, int> */
    private array $counts = [];

    /**
     * @return list<mixed>
     */
    public function all(): array
    {
        $out = [];
        foreach ([null, 0, 1, '0', 'a', [], [1], 1.5] as $value) {
            $out[] = [
                $this->returned($value), $this->opposite($value), $this->branches($value), $this->chosen($value), $this->loose($value),
                $this->negations($value), $this->joined($value, 1), $this->joined(1, $value),
            ];
        }
        foreach ([[1, 2], [2, 1], [2, 2]] as [$a, $b]) {
            $out[] = [$this->ordered($a, $b), $this->floats($a, $b), $this->floats(NAN, $b), $this->arrays([$a], ['x' => $b]), $this->either($a > 1, $b > 1), $this->same($a > 1)];
        }

        return [
            ...$out,
            $this->both(true), $this->both(false), $this->documented('1'), $this->assigned(3), $this->commented(1), $this->early([3, 1, 2]), $this->early([]), $this->valued(1), $this->valued(0), $this->keyed([1 => 'a'], 1.0), $this->wide(1, 2), $this->wide(2, 1),
            $this->rounds([1, 2, 3, 4]), $this->exits(1), $this->exits(2), $this->exits(3), $this->chained(5), $this->chained(-5), $this->text(true), $this->lends(true), $this->lends(false),
            $this->mixed(true), $this->calls, $this->counts, iterator_to_array($this->generated(true)), iterator_to_array($this->generated(false)),
        ];
    }

    private function returned(mixed $value): bool
    {
        if ($value) {
            return true;
        }

        return false;
    }

    private function opposite(mixed $value): bool
    {
        if ($value === null) {
            return false;
        } else {
            return true;
        }
    }

    private function branches(mixed $value): bool
    {
        if ($value || $this->called()) {
            $known = true;
        } else {
            $known = false;
        }

        return $known;
    }

    /**
     * @return list<mixed>
     */
    private function chosen(mixed $value): array
    {
        return [is_int($value) ? true : false, $value ? true : false, $value ? false : true, !($value === 1 ? false : true), is_int($value) || $value ? 1 : 0];
    }

    /**
     * @return list<mixed>
     */
    private function loose(mixed $value): array
    {
        return [$value == true, $value == false, !($value == 1), !($value != 1), $value === true, !$value == false];
    }

    /**
     * @return list<mixed>
     */
    private function negations(mixed $value): array
    {
        $is = is_string($value);

        return [!!$value, !!$is, !($value === null), !($value !== null) || $is, !!$is . 'x', !(!($value)), !($is and $value)];
    }

    /**
     * @return list<bool>
     */
    private function ordered(int $a, int $b): array
    {
        return [!($a < $b), !($a <= $b), !($a > $b), !($a >= $b), !($a <=> $b)];
    }

    /**
     * @return list<bool>
     */
    private function floats(float $a, float $b): array
    {
        return [!($a < $b), !($a <= $b), !($a == $b), !($a === $b)];
    }

    /**
     * @param array<mixed> $a
     * @param array<mixed> $b
     *
     * @return list<bool>
     */
    private function arrays(array $a, array $b): array
    {
        return [!($a < $b), !($a > $b), !($a == $b)];
    }

    /**
     * @return list<mixed>
     */
    private function either(bool $a, bool $b): array
    {
        return [$a === true, $a === false, true == $b, $a !== true || $b != false, ($a && $b) === false, ($a || $b) === true ? 1 : 2, $a === false . '', $a == $b];
    }

    private function same(bool $a): string
    {
        $text = $a === false ? 'no' : 'yes';
        echo$a === false, "\n";

        return $text;
    }

    private function called(): bool
    {
        $this->calls++;

        return false;
    }

    private function joined(mixed $a, mixed $b): string
    {
        if ($a) {
            if ($b || $this->called()) {
                return 'both';
            }
        }
        if ($a) {
            if ($b) {
                $this->counts['both'] = 1;
            } else {
                $this->counts['one'] = 1;
            }
        }
        if ($a) {
            // the second one says more
            if ($b) {
                $this->counts['commented'] = 1;
            }
        }
        if ($b) {
            if ($a) {
                $this->counts['text'] = strlen('two
                    lines');
            }
        }
        if ($b) {
            $this->called();
            if ($a) {
                $this->called();
            }
        }

        return 'none';
    }

    private function both(bool $a): int
    {
        $n = 0;
        if ($a):
            if ($n === 0):
                $n = 1;
            endif;
        endif;
        if ($a and $n)
            if ($b = $n)
                $n += $b;

        return $n;
    }

    /**
     * @param bool $flag
     */
    private function documented($flag): mixed
    {
        if ($flag) {
            return true;
        }

        return $flag === true;
    }

    private function assigned(int $n): bool
    {
        if ($half = intdiv($n, 2)) {
            $this->counts['half'] = $half;
        }
        if ($half = intdiv($n, 4)) {
            return true;
        }

        return false;
    }

    private function commented(int $n): bool
    {
        if ($n === 1) {
            // only the first
            return true;
        }

        return false;
    }

    /**
     * @param list<int> $items
     */
    private function early(array $items): void
    {
        $this->calls++;
        if ($items !== []) {
            // the smallest first
            sort($items);
            $this->counts['first'] = $items[0];
            foreach ($items as $item) {
                $this->calls += $item;
            }
            $this->counts['last'] = $items[count($items) - 1]; // the largest
        }
    }

    /**
     * @param list<int> $items
     */
    private function rounds(array $items): int
    {
        $sum = 0;
        foreach ($items as $item) {
            if ($item % 2 === 0) {
                $sum += $item;
                if ($sum > 4) {
                    $sum -= 1;
                }
                $this->counts["round $item"] = $sum;
            }
        }
        foreach ($items as $item) {
            if ($item > 1 && $sum > 0) {
                $sum += $item;
                $sum += $item;
                $sum += $item;
                $sum += $item;
            }
        }

        return $sum;
    }

    private function valued(int $n): mixed
    {
        if (!$this->called() && $n > 5) {
            $n++;
        }
        if (!$n) {
            $n += 2;
            $n += 3;
            $n += 4;

            return $n;
        }

        return null;
    }

    /**
     * @param array<int, string> $items
     */
    private function keyed(array $items, float $key): string
    {
        return isset($items[$key]) ? $items[$key] : 'none';
    }

    private function wide(int $first, int $second): string
    {
        if ($first > 0 && $second > 0 && $first !== $second) {
            if (str_contains((string) ($first + $second), '3') && str_starts_with((string) $first, '1')) {
                return 'wide';
            }
        }

        return 'narrow';
    }

    private function exits(int $n): string
    {
        if ($n === 1) {
            return 'one';
        } elseif ($n === 2) {
            return 'two';
        } else {
            // all others
            $text = 'many';

            return $text;
        }
    }

    private function chained(int $n): int
    {
        while ($n > 0) {
            if ($n > 3) {
                break;
            } else {
                $n--;
            }
        }
        if ($n > 0) {
            $n = 0;
        } else {
            $n = 1;
        }

        return $n;
    }

    private function text(bool $a): string
    {
        if ($a) {
            return 'a';
        } else {
            return 'b
                c';
        }
    }

    private function lends(bool $flag): bool
    {
        $this->flips($flag);
        try {
            $this->flips($flag === true);
        } catch (\Error $e) {
            return $flag === true;
        }

        return false;
    }

    private function flips(bool &$flag): bool
    {
        $flag = !$flag;

        return $flag;
    }

    private function mixed(bool $a): int
    {
        if ($a) {
            return 1;
        } else {
            if (!function_exists('App\declared')) {
                function declared(): int
                {
                    return 2;
                }
            }

            return declared();
        }
    }

    /**
     * @return \Generator<int, int>
     */
    private function generated(bool $a): \Generator
    {
        if ($a) {
            yield 1;
            yield 2;
            yield 3;
            yield 4;
        }
    }
}

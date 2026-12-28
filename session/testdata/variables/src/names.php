<?php

namespace Names;

final class Point
{
    /**
     * @param int $left from the left
     * @param int $top
     */
    public function __construct(private int $left, int $top)
    {
        $this->left = $left + $top;
    }

    /** @return ($wide is true ? int : string) */
    public function moved(bool $wide): int|string
    {
        return $wide ? $this->left : '';
    }

    public string $text {
        get { $text = 'a'; return $text; }
        set(string $given) { $this->text = $given; }
    }
}

interface Mover { public function by(int $steps): int; }

final class Slow implements Mover { public function by(int $steps): int { return $steps; } }

function makes(Mover $mover): int
{
    $point = new Point(left: 1, top: 2);
    $slow = new Slow();

    return $mover->by(steps: 1) + $slow->by(steps: 2) + $point->moved(wide: true);
}

function captures(int $n): int
{
    $total = 0;
    $add = function (int $n) use (&$total): void { $inner = $n; $total += $inner; };
    $twice = fn(int $x): int => $x * $n + $total;
    $nested = fn(int $n): \Closure => fn(): int => $n + $total;
    $add($n);

    return $twice($total) + $nested(1)();
}

/** @param list<int> $list */
function sums(array $list): int
{
    static $calls = 0;
    $sum = 0;
    foreach ($list as $at => $item) {
        /** @var int $item */
        $sum += $item * $at;
    }
    try {
        [$first, 'k' => $second] = $list;
    } catch (\Throwable $e) {
        $first = $second = $e->getLine();
    }

    return $sum + $first + $second + ++$calls;
}

function packs(string $name, string $key): array
{
    $age = 3;

    return compact('name', ['age']) + compact($key);
}

function unpacks(array $data): string
{
    extract($data);
    $title = $data['title'] ?? 'none';

    return $$title . $title;
}

function shares(): int
{
    global $counter;
    $local = $counter + $GLOBALS['counter'];

    return $local + $_GET['n'];
}

function declares(): int { $n = 1; $o = new class { public function n(int $n): int { return $n; } }; return $o->n($n); }


final class Kinds { public static int $count = 0; public static function next(string $which): int { return self::$count++ + self::$$which; } }

function undefined(): int { return $nothing; }

/** @param callable(int $given): int $call */
function calls(callable $call): int { return $call(...[1]); }

/** @param list<Point> $points */
function counts(array $points): int { return count($points); }

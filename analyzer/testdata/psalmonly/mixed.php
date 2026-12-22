<?php

namespace App\Mixed;

final class Holder
{
    public $anything;

    /** @var mixed */
    public $stated;

    public ?string $label = null;

    public function assigns($given, array $items, callable $make): array
    {
        $copy = $given;
        $item = $items['a'];
        $deep = $given['a']['b'] ?? null;
        $made = $make();
        $called = $given->build();
        $read = $this->anything;
        $said = $this->stated;
        $kept = [];
        foreach ($items as $each) {
            $kept[] = $each;
        }

        return [$copy, $item, $deep, $made, $called, $read, $said, $kept];
    }

    public function decided($given, $checked, array $items): array
    {
        $copy = $given;
        if (is_string($copy)) {
            return [$copy];
        }
        $kept = isset($checked) ? 1 : 2;
        $sure = $checked;
        foreach ($items as $each) {
            if (!is_array($each)) {
                throw new \LogicException('no array');
            }
        }
        /** @var string $told */
        $told = $given;
        $_ignored = $given;

        return [$kept, $sure, $told, $_ignored];
    }

    public function property($given): void
    {
        $this->anything = $given;
    }
}

final class Closures
{
    public function handler(): \Closure
    {
        return function ($next) {
            return function ($request, int $times) use ($next) {
                return $next($request, $times);
            };
        };
    }

    public function known(): \Closure
    {
        return function (int $times) {
            return $times + 1;
        };
    }

    public function several(): \Closure
    {
        return function ($next) {
            if (random_int(0, 1) === 1) {
                return 'none';
            }

            return $next();
        };
    }

    public function chosen(bool $flag): \Closure
    {
        return $flag ? function ($one) {
            return 1;
        } : fn ($two): int => 2;
    }

    /** @return array<int, int> */
    public function passed(array $numbers): array
    {
        return array_map(function ($number) {
            return (int) $number;
        }, $numbers);
    }

    /** @param array{done: callable(int): void} $handlers */
    public function takes(array $handlers): void
    {
        $handlers['done'](1);
    }

    public function shaped(): void
    {
        $this->takes(['done' => function ($count): void {
            echo $count;
        }]);
    }
}

function joins(?string $name, Holder $holder, string $path): string
{
    $size = filesize($path);
    $where = getcwd() . '/' . $holder->label;
    $where .= $size;

    return $where . $name;
}

function joinsProven(?string $name, ?string $loose, ?string $handed): string
{
    $text = '';
    if ($loose != '') {
        $text .= $loose;
    }
    if ($name !== null) {
        $text .= $name;
    }
    needs($handed);
    $text .= array_reduce([$text], static fn (?string $carry, string $one): string => $one . 'x');

    return $text . $handed;
}

function needs(?string $value): void
{
    echo $value ?? '';
}

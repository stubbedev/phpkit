<?php

declare(strict_types=1);

namespace Agreed\Itemoverrides;

interface Holder
{
    /** @return array<string, int> */
    public function sizes(): array;

    /** @return list<int> */
    public function counts(): array;

    /** @return array<string, list<int>> */
    public function nested(): array;

    /** @param array<string, int> $sizes */
    public function hold(array $sizes): void;
}

final class Texts implements Holder
{
    /** @return array<string, string> */
    public function sizes(): array
    {
        return ['a' => 'b'];
    }

    /** @return list<string> */
    public function counts(): array
    {
        return ['a'];
    }

    /** @return array<string, list<string>> */
    public function nested(): array
    {
        return ['a' => ['b']];
    }

    /** @param array<string, string> $sizes */
    public function hold(array $sizes): void
    {
        foreach ($sizes as $size) {
            echo strlen($size), "\n";
        }
    }
}

final class Numbered implements Holder
{
    /** @return array<string, int<0, max>> */
    public function sizes(): array
    {
        return ['a' => 1];
    }

    /** @return array{} */
    public function counts(): array
    {
        return [];
    }

    /** @return array<string, array{int}> */
    public function nested(): array
    {
        return ['a' => [1]];
    }

    /** @param array<int|string> $sizes */
    public function hold(array $sizes): void
    {
        echo count($sizes), "\n";
    }
}

function total(Holder $holder): int
{
    $total = 0;
    foreach ($holder->counts() as $count) {
        $total += intdiv($count, 1);
    }
    return $total;
}

function given(Holder $holder): void
{
    $holder->hold(['a' => 1]);
}

foreach ([total(...), given(...)] as $call) {
    try {
        $call(new Texts());
    } catch (\TypeError $error) {
        echo $error->getMessage(), "\n";
    }
}

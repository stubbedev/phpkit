<?php

namespace VarTagLoop;

/** @param list<int> $items */
function loop(array $items): void
{
    foreach ($items as $item) {
        /** @var string $label */
        $label = 1;
        echo $label, $item;
    }
    while (rand(0, 1) === 1) {
        /** @var string */
        $other = 1;
        echo $other;
    }
    $closure = function (): void {
        /** @var string $inner */
        $inner = 1;
        echo $inner;
    };
    $closure();
}

final class Holder
{
    public function method(): void
    {
        /** @var string $inMethod */
        $inMethod = 1;
        echo $inMethod;
    }
}

/** @var string $top */
$top = 1;
echo $top;

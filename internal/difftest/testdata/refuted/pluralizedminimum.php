<?php

namespace Illuminate\Support;

$measured = [];

function abs(int|float $number): int|float
{
    global $measured;

    return $measured[] = \abs($number);
}

$held = Pluralizer::plural('word', PHP_INT_MIN) !== '' && $measured === [-(float) PHP_INT_MIN];
$untyped = new class implements \Countable {
    #[\ReturnTypeWillChange]
    public function count()
    {
        return '2';
    }
};
foreach ([$untyped, new \ArrayObject([1, 2]), [1, 2]] as $two) {
    $measured = [];
    $held = $held
        && Pluralizer::plural('car', $two) === 'cars'
        && Str::plural('car', $two) === 'cars'
        && $measured === [2, 2]
        && (!extension_loaded('intl') || Str::plural('car', $two, true) === '2 cars');
}

return $held;

<?php

use Illuminate\Support\Str;

$held = true;
$generated = static function () {
    yield 'one';
    yield 'two';
};
$nested = new class implements IteratorAggregate {
    public function getIterator(): Traversable
    {
        return new ArrayObject(['one', 'two']);
    }
};
foreach ([$generated, static fn () => new ArrayIterator(['one', 'two']), static fn () => $nested] as $subject) {
    foreach ([true, false] as $caseSensitive) {
        $held = $held
            && Str::replace('o', '0', $subject(), $caseSensitive) === ['0ne', 'tw0']
            && Str::remove('o', $subject(), $caseSensitive) === ['ne', 'tw'];
    }
}

return $held;

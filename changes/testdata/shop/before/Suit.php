<?php
namespace App;

enum Suit: string
{
    case Hearts = 'h';
    case Spades = 's';

    public function label(): string
    {
        return ucfirst($this->value) . self::Hearts->value;
    }
}

if (PHP_VERSION_ID > 80000) {
    function choose() { return 1; }
} else {
    function choose() { return 2; }
}
echo choose();

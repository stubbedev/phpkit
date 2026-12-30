<?php
namespace App;

enum Suit: string
{
    case Spades = 's';
    case Hearts = 'h';

    public function label(): string
    {
        return ucfirst($this->value) . self::Hearts->value;
    }
}

if (PHP_VERSION_ID > 80100) {
    function choose() { return 1; }
} else {
    function choose() { return 2; }
}
echo choose();

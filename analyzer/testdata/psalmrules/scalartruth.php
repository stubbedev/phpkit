<?php

final class ScalarTruth
{
    /** @var string|int|float|bool|resource|\Traversable|null */
    public $input;

    /** @var string|int|float|bool */
    public $scalar;

    /** @param array<string, mixed> $given */
    public function read(array $given, string $class): void
    {
        if ($this->input) {
            echo 1;
        }
        if ($this->scalar) {
            echo 1;
        }
        $named = $given['named'] ?? null;
        self::takesText($named);
        if ($named) {
            echo 1;
        }
        $counted = $given['counted'];
        self::takesCount($counted);
        if ($counted) {
            echo 1;
        }
        $unknown = $given['unknown'];
        if ($unknown && self::takesText($unknown)) {
            echo 1;
        }
        echo key(class_implements($class)) ?: 'class';
    }

    private static function takesText(?string $text): bool
    {
        return $text === 'a';
    }

    private static function takesCount(int $count): bool
    {
        return $count === 1;
    }
}

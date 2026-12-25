<?php
namespace RepeatedLoops;

use Nope\Emoji;

class Repeated
{
    public function a(?string $l): ?Emoji
    {
        while (null !== $l) {
            return Emoji::create("a-$l");
        }
        return null;
    }

    public function b(?string $l): ?Emoji
    {
        while (null !== $l) {
            try {
                return Emoji::create("a-$l");
            } catch (\RuntimeException) {
                $l = self::next($l);
            }
        }
        return null;
    }

    public function c(?string $l): ?string
    {
        foreach ([1, 2] as $_) {
            $x = Emoji::create("a-$l");
            echo $x;
        }
        while (true) {
            $x = Emoji::create("a-$l");
            echo $x;
        }
    }

    public function d(?string $l): ?string
    {
        while (rand()) {
            if (rand()) {
                return Emoji::create("a-$l");
            }
        }
        do {
            $x = Emoji::create("a-$l");
            echo $x;
        } while (rand());
        return null;
    }

    private static function next(string $l): ?string { return $l === 'a' ? null : 'a'; }
}
class Ended
{
    public function e(?string $l): ?string
    {
        foreach ([1, 2] as $_) {
            return Emoji::create("a-$l");
        }
        foreach ([1, 2] as $_) {
            strlen($l);
            if (rand()) {
                return Emoji::create("a-$l");
            }
        }
        return null;
    }

    public function f(?string $l): void
    {
        while (true) {
            $x = Emoji::create("a-$l");
            echo $x;
            break;
        }
    }
}

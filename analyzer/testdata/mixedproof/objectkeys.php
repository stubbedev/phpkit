<?php

namespace MixedProof\ObjectKeys;

final class Point
{
    public int $x = 1;
}

final readonly class Fixed
{
    public function __construct(public int $x) {}
}

enum Suit: string
{
    case Hearts = 'H';
}

final class Keys
{
    public function dynamic(Point $point): bool
    {
        foreach (get_object_vars($point) as $key => $_) {
            if ($key === 5) {
                return true;
            }
        }

        return false;
    }

    public function any(object $of): bool
    {
        foreach (get_object_vars($of) as $key => $_) {
            if ($key === 5) {
                return true;
            }
        }

        return false;
    }

    public function refused(Fixed $fixed): bool
    {
        foreach (get_object_vars($fixed) as $key => $_) {
            if ($key === 5) {
                return true;
            }
        }

        return false;
    }

    public function ofCase(Suit $suit): bool
    {
        foreach (get_object_vars($suit) as $key => $_) {
            if ($key === 5) {
                return true;
            }
        }

        return false;
    }
}

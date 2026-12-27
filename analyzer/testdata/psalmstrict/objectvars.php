<?php

namespace PsalmStrict\ObjectVars;

final class Point
{
    public int $x = 1;
}

#[\AllowDynamicProperties]
class Open
{
    public int $x = 1;
}

class Below extends Open
{
}

final class Names
{
    public function anyObject(object $of): void
    {
        foreach (get_object_vars($of) as $name => $_) {
            echo (string) $name;
        }
    }

    public function decoded(\stdClass $of): void
    {
        foreach (get_object_vars($of) as $name => $_) {
            echo (string) $name;
        }
    }

    public function dynamic(Below $of): void
    {
        foreach (get_object_vars($of) as $name => $_) {
            echo (string) $name;
        }
    }

    public function declared(Point $of): void
    {
        foreach (get_object_vars($of) as $name => $_) {
            echo (string) $name;
        }
    }

    /** @return array<string, mixed> */
    public function handedOn(object $of): array
    {
        return get_object_vars($of);
    }
}

<?php

namespace App\ByRefCallables;

function closure(): int
{
    $fill = function (&$out): void {
        $out = 1;
    };
    $fill($created);
    return $created;
}

function named(): int
{
    $fill = function (int ...$values): void {
    };
    $fill(1, 2);
    $collect = static function (&...$outs): void {
    };
    $collect($first, $second);
    return 1;
}

interface Redirecting
{
}

class Matcher
{
    /**
     * @return list<string>
     */
    public function allowed(string $path): array
    {
        if (!$this instanceof Redirecting) {
            return [];
        }
        $allow = [];
        $this->collect($path, $allow);
        if ($allow) {
            return $allow;
        }
        return ['GET'];
    }

    /**
     * @param list<string> $allow
     */
    private function collect(string $path, array &$allow): void
    {
        $allow = [$path];
    }
}

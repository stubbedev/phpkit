<?php
namespace Agreed\Negatedsums;
class Limits {
    const MAX = 20;
    /** @param list<int> $all @return list<int> */
    public function last(array $all, int|float $declared): array {
        $left = static::MAX - count($all);
        \array_slice($all, -$declared);
        return \array_slice($all, -$left);
    }
}

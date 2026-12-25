<?php

use Illuminate\Support\Collection;
use Illuminate\Support\LazyCollection;

enum GroupedSuit
{
    case Hearts;
}

enum GroupedRank: string
{
    case Ace = 'ace';
}

$text = new class() {
    public function __toString(): string
    {
        return 'text';
    }
};
$groups = [1, 'name', '7', GroupedSuit::Hearts, GroupedRank::Ace, $text];
$keyed = static function (iterable $groups): bool {
    foreach ($groups as $key => $rows) {
        if (!is_int($key) && !is_string($key)) {
            return false;
        }
    }

    return true;
};

foreach ([Collection::class, LazyCollection::class] as $class) {
    $pick = static fn (int $at): mixed => $groups[$at];
    if (!$keyed($class::make(array_keys($groups))->groupBy($pick)) || !$keyed($class::make([['group' => 'a']])->groupBy('group'))) {
        return false;
    }
    foreach (array_keys($groups) as $at) {
        if (!$keyed($class::make([$at])->groupBy($pick, true))) {
            return false;
        }
    }
}

return true;

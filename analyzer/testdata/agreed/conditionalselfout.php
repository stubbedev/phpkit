<?php
namespace Agreed\Conditionalselfout;
use function Agreed\shown;
/** @template K of array-key
 * @template V */
class Items {
    /** @param V $value
     * @param K|null $key
     * @return $this
     * @phpstan-this-out ($key is null ? static<K|int, V> : $this) */
    public function put($value, $key = null) { return $this; }
}
/** @param Items<string, int> $items
 * @param Items<string, int> $keyed */
function put(Items $items, Items $keyed): void {
    $items->put(1);
    shown($items);
    $keyed->put(1, 'a');
    shown($keyed);
}

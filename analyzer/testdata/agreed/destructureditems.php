<?php
namespace Agreed\Destructureditems;
class Blocking {
    /** @param array<mixed> $keys */
    private function take(array $keys, int $n): void {}
    /** @param array<mixed> $arguments */
    public function own(array $arguments): void {
        if (count($arguments) === 2 && is_array($arguments[0])) {
            [$arguments, $timeout] = $arguments;
            \Agreed\shown($arguments);
            $this->take($arguments, $timeout);
        }
    }
    /** @param array<mixed> $a */
    public function keyed(array $a): void {
        if (is_int($a['n']) && is_array($a[1])) {
            ['n' => $n, 1 => $list] = $a;
            $this->take($list, $n);
            [, $second] = $a;
            $this->take($second, 1);
            [$first] = $a;
            $this->take($first, 1);
        }
    }
    /** @param array<mixed> $a */
    public function changed(array $a): void {
        if (is_array($a[0])) {
            $a = [1, 'x'];
            [$zero] = $a;
            $this->take($zero, 1);
        }
    }
}

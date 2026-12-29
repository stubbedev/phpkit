<?php
namespace WrittenLater;
class Part {}
class Form {
    /** @return array<Part> */
    public function parts(array $fields): array { return $this->prepare($fields); }
    private function prepare(array $fields): array {
        $values = [];
        $prepare = function ($item, $key, $root = null) use (&$values, &$prepare) {
            if (is_array($item)) {
                array_walk($item, $prepare, $key);
                return;
            }
            $values[] = $this->one();
        };
        array_walk($fields, $prepare);
        return $values;
    }
    private function one(): Part { return new Part(); }
    private function count(callable $run) {
        $n = 0;
        $add = function () use (&$n) { $n++; };
        $run($add);
        return $n;
    }
    public function counted(callable $run): int { return $this->count($run); }
    private function between(array $all) {
        $from = 1;
        $to = null;
        $copy = function () use (&$from, &$to) { $to = $from; };
        $from = 's';
        array_walk($all, $copy);
        return $to;
    }
    public function copied(array $all): ?int { return $this->between($all); }
    private function changed(callable $run) {
        $n = 0;
        $hand = function () use (&$n) { change($n); };
        $run($hand);
        return $n;
    }
    public function handed(callable $run): int { return $this->changed($run); }
    private function named(callable $run, string $name) {
        $n = 0;
        $set = function () use (&$n) { $n = 1; };
        $$name = 'x';
        $run($set);
        return $n;
    }
    public function byName(callable $run): int { return $this->named($run, 'n'); }
}
function change(mixed &$x): void { $x = 'c'; }
$form = new Form();
$run = fn(callable $f) => $f();
echo count($form->parts([1, [2, 3]])), $form->counted($run), "\n";
foreach (['copied' => [1], 'handed' => $run, 'byName' => fn() => 1] as $method => $given) {
    try { echo $form->$method($given), "\n"; } catch (\TypeError $e) { echo $e->getMessage(), "\n"; }
}

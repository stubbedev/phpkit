<?php

namespace KeptGenerators;

/** @return \Generator<int, int> */
function numbers(): \Generator
{
    yield 1;
}

/** @param iterable<int> $items */
function spend(iterable $items): void
{
    foreach ($items as $item) {
        echo $item;
    }
}

final class Holder
{
    /** @var list<\Generator<int, int>> */
    private array $held = [];

    /** @var \Generator<int, int>|null */
    private ?\Generator $one = null;

    public function appended(): void { $g = numbers(); $this->held[] = $g; spend($g); spend($this->held[0] ?? []); $this->held = []; }
    public function stored(): void { $g = numbers(); $this->one = $g; foreach ($g as $x) { echo $x; } spend($this->one ?? []); $this->one = null; }
    public function replaced(): void { $this->one = numbers(); $old = $this->one; $this->one = numbers(); spend($old); spend($old); $this->one = null; }
    public function left(): void { $g = numbers(); $this->one = $g; spend($g); }
    public function leftInArray(): void { $g = numbers(); $this->held = [$g]; spend($g); }

    public function cleared(): void { $g = numbers(); $this->held[] = $g; spend($g); $this->held = []; }
    public function clearedByMethod(): void { $g = numbers(); $this->one = $g; spend($g); $this->clear(); }
    public function onceEach(): void { $this->one = numbers(); $old = $this->one; $this->one = numbers(); spend($old); spend($this->one ?? []); $this->one = null; }

    private function clear(): void { $this->one = null; }

    public function reads(): void
    {
        if ($this->one !== null) {
            spend($this->one);
            $this->one = null;
        }
        foreach ($this->held as $held) {
            spend($held);
        }
        $this->held = [];
    }
}

(new Holder())->appended();
(new Holder())->stored();
(new Holder())->replaced();
(new Holder())->left();
(new Holder())->leftInArray();
(new Holder())->cleared();
(new Holder())->clearedByMethod();
(new Holder())->onceEach();
(new Holder())->reads();

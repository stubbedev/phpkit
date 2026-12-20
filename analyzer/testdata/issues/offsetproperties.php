<?php
namespace App\OffsetProperties;

final class Registry
{
    /** @var list<int>|null */
    private ?array $list = null;
    /** @var array<string, int> */
    private array $counts = [];
    /** @var \WeakMap<object, bool>|null */
    private ?\WeakMap $seen = null;

    public function fill(object $item, string $name): void
    {
        $this->list[] = 1;
        $this->list[5] = 2;
        $this->counts[] = 3;
        $this->counts[$name] = 'x';
        $this->seen[$item] = true;
        $this->seen ??= new \WeakMap();
        $this->seen[$item] = true;
    }

    /** @return array{list<int>|null, array<string, int>, \WeakMap<object, bool>|null} */
    public function all(): array
    {
        return [$this->list, $this->counts, $this->seen];
    }
}

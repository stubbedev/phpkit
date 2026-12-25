<?php

namespace App\WrittenBeneath;

final class Node
{
    public ?string $name = null;
    public ?string $label = null;
    /** @var array<string, Node> */
    public array $children = [];
    public ?Node $child = null;
}

final class Holder
{
    private ?Node $next = null;
    private ?Node $other = null;
    /** @var array<string, Node> */
    private array $nodes = [];

    public function rename(): string
    {
        if ($this->next === null || $this->next->name === null) {
            return '';
        }
        $this->clearName();

        return $this->next->name;
    }

    public function keepBoth(): ?string
    {
        if ($this->next === null || $this->other === null) {
            return '';
        }
        $this->clearName();

        return $this->next->name . $this->other->name;
    }

    public function replaced(): ?string
    {
        if ($this->next === null) {
            return '';
        }
        $this->clearNext();

        return $this->next->name;
    }

    public function replacedAndRenamed(): ?string
    {
        if ($this->next === null) {
            return '';
        }
        $this->renameThenClear();

        return $this->next->name;
    }

    public function itemRenamed(): ?string
    {
        if (!isset($this->nodes['a']) || $this->nodes['a']->name === null) {
            return '';
        }
        $this->clearItemName();

        return $this->nodes['a']->label . \strlen($this->nodes['a']->name);
    }

    public function itemReplaced(): ?string
    {
        if (!isset($this->nodes['a'])) {
            return '';
        }
        $this->clearItem();

        return $this->nodes['a']->label;
    }

    public function renamedElsewhere(self $holder): string
    {
        if ($holder->next === null || $holder->next->name === null) {
            return '';
        }
        $this->clearNameOf($holder);

        return $holder->next->name;
    }

    public function aliased(): string
    {
        $next = $this->next;
        if ($next === null || $next->name === null) {
            return '';
        }
        $this->clearName();

        return $next->name;
    }

    private function clearNameOf(self $holder): void
    {
        if ($holder->next !== null) {
            $holder->next->name = null;
        }
    }

    private function clearName(): void
    {
        if ($this->next !== null) {
            $this->next->name = null;
        }
    }

    private function clearNext(): void
    {
        $this->next = null;
        $this->other = new Node();
    }

    private function renameThenClear(): void
    {
        if ($this->next !== null) {
            $this->next->name = null;
        }
        $this->next = null;
    }

    private function clearItemName(): void
    {
        $this->nodes['a']->name = null;
    }

    private function clearItem(): void
    {
        unset($this->nodes['a']);
    }

    public function fill(Node $node): void
    {
        $this->next = $node;
        $this->nodes['a'] = $node;
    }
}

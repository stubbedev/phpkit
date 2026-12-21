<?php

namespace App\PropertyUses;

final class Plain
{
    private $untyped;
    private int $typed;
    private ?int $nullable = null;
    private static int $shared;
    private int $written;
    private int $unsetOnly;
    private int $unused;

    public function __construct(private int $promoted)
    {
    }

    public function read(): int
    {
        $this->written = 2;
        unset($this->unsetOnly);
        return (int) $this->untyped + $this->typed + (int) $this->nullable + self::$shared + $this->promoted;
    }
}

final class Writes
{
    private string $compound = '';
    private ?int $coalesced;
    private int $counter;
    /** @var list<string> */
    private array $matches;
    private int $looped;
    private int $listed;
    /** @var list<int> */
    private array $appended;
    private int $referenced;
    private int $closured;
    private int $other;

    /** @param list<int> $values */
    public function run(array $values, self $peer): string
    {
        $this->compound .= 'x';
        $this->coalesced ??= 1;
        $this->counter++;
        preg_match('/x/', 'x', $this->matches);
        foreach ($values as $this->looped) {
        }
        [$this->listed] = $values;
        $this->appended[] = 1;
        $alias = &$this->referenced;
        $write = function (): void {
            $this->closured = 1;
        };
        $write();
        $peer->other = 1;
        return $this->compound . $this->coalesced . $this->counter . count($this->matches) . $this->looped . $this->listed
            . count($this->appended) . $alias . $this->closured . $this->other;
    }
}

final class Hooks
{
    private int $virtualGet {
        get => 1;
    }
    private int $shortSet {
        set => $value;
    }
    private int $backed = 0 {
        get => $this->backed;
        set => $this->backed = $value;
    }
    private int $virtualSet {
        set {
            echo $value;
        }
    }
    private int $readGet {
        get => 2;
    }
    private int $neverSet {
        set {
            echo $value;
        }
    }

    public function use(): int
    {
        $this->virtualSet = 1;
        return $this->readGet;
    }
}

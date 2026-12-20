<?php
namespace App\PropertyHooks;

final class Box
{
    public int $blockGet {
        get {
            return 'x';
        }
    }

    public int $arrowGet {
        get => 'x';
    }

    public int $arrowSet {
        set => 'x';
    }

    public int $blockSet {
        set {
            $this->blockSet = strlen($value);
        }
    }

    public string $typedSet {
        set(string|int $raw) {
            $this->typedSet = (string) $raw;
        }
    }

    public int $missing {
        get {
            if (rand(0, 1)) {
                return 1;
            }
        }
    }

    public int $undefined {
        get => $nope;
    }

    public function __construct(
        public int $promoted { get => 'y'; },
    ) {
    }

    public int $fine {
        get => $this->fine + 1;
        set => $value * 2;
    }
}

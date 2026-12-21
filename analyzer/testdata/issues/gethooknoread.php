<?php
namespace App\GetHookNoRead;

final class Hooks
{
    public int $virtual { get => 5; }
    public int $backedBySet { get => 5; set { $this->backedBySet = $value; } }
    public int $arrowSet { get => 5; set => $value * 2; }
    public int $reads { get => $this->reads * 2; }
    public int $writesOnly { get { $this->writesOnly = 1; return 1; } }
    public int $compound { get { $this->compound += 1; return 1; } }
    public int $closure { get { $f = fn() => $this->closure; return $f(); } set { $this->closure = $value; } }
    public int $isset { get { return isset($this->isset) ? 1 : 2; } set { $this->isset = $value; } }
    public function __construct(
        public int $promoted { get => 3; set { $this->promoted = $value; } },
    ) {}
}

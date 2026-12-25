<?php
namespace Strict\Unknowncalls;
class A extends Missing {
    public function checkedBefore(): void { if (isset($this->dynamic)) { $this->unk(); $this->dynamic = 3; } }
}

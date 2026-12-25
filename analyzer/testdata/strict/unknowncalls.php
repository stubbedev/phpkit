<?php
namespace Strict\Unknowncalls;
class A extends Missing {
    public function assignedAfterCheck(): void { if (isset($this->dynamic)) { $this->dynamic = 1; $this->unk(); echo $this->dynamic; } }
}

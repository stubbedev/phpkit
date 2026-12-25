<?php

namespace App\ConstructorChains;

final class Chained
{
    protected \stdClass $held;

    public function __construct(int $steps)
    {
        $this->step0($steps);
        if ($steps === 5) {
            $this->held = new \stdClass();
        }
    }

    private function step0(int $steps): void
    {
        if ($steps > 0) {
            $this->step1($steps);
        } elseif ($steps < -0) {
            $this->step1($steps);
        } else {
            $this->step1($steps);
        }
    }

    private function step1(int $steps): void
    {
        if ($steps > 1) {
            $this->step2($steps);
        } elseif ($steps < -1) {
            $this->step2($steps);
        } else {
            $this->step2($steps);
        }
    }

    private function step2(int $steps): void
    {
        if ($steps > 2) {
            $this->step3($steps);
        } elseif ($steps < -2) {
            $this->step3($steps);
        } else {
            $this->step3($steps);
        }
    }

    private function step3(int $steps): void
    {
        if ($steps > 3) {
            $this->step4($steps);
        } elseif ($steps < -3) {
            $this->step4($steps);
        } else {
            $this->step4($steps);
        }
    }

    private function step4(int $steps): void
    {
        if ($steps > 4) {
            $this->step5($steps);
        } elseif ($steps < -4) {
            $this->step5($steps);
        } else {
            $this->step5($steps);
        }
    }

    private function step5(int $steps): void
    {
        if ($steps > 5) {
            $this->step6($steps);
        } elseif ($steps < -5) {
            $this->step6($steps);
        } else {
            $this->step6($steps);
        }
    }

    private function step6(int $steps): void
    {
        if ($steps > 6) {
            $this->step7($steps);
        } elseif ($steps < -6) {
            $this->step7($steps);
        } else {
            $this->step7($steps);
        }
    }

    private function step7(int $steps): void
    {
        if ($steps > 7) {
            $this->step8($steps);
        } elseif ($steps < -7) {
            $this->step8($steps);
        } else {
            $this->step8($steps);
        }
    }

    private function step8(int $steps): void
    {
        if ($steps > 8) {
            $this->step9($steps);
        } elseif ($steps < -8) {
            $this->step9($steps);
        } else {
            $this->step9($steps);
        }
    }

    private function step9(int $steps): void
    {
        if ($steps > 9) {
            $this->step10($steps);
        } elseif ($steps < -9) {
            $this->step10($steps);
        } else {
            $this->step10($steps);
        }
    }

    private function step10(int $steps): void
    {
        if ($steps > 10) {
            $this->step11($steps);
        } elseif ($steps < -10) {
            $this->step11($steps);
        } else {
            $this->step11($steps);
        }
    }

    private function step11(int $steps): void
    {
        if ($steps > 11) {
            $this->step12($steps);
        } elseif ($steps < -11) {
            $this->step12($steps);
        } else {
            $this->step12($steps);
        }
    }

    private function step12(int $steps): void
    {
        if ($steps > 12) {
            $this->step13($steps);
        } elseif ($steps < -12) {
            $this->step13($steps);
        } else {
            $this->step13($steps);
        }
    }

    private function step13(int $steps): void
    {
        if ($steps > 13) {
            $this->step14($steps);
        } elseif ($steps < -13) {
            $this->step14($steps);
        } else {
            $this->step14($steps);
        }
    }

    private function step14(int $steps): void
    {
        if ($steps > 14) {
            $this->step15($steps);
        } elseif ($steps < -14) {
            $this->step15($steps);
        } else {
            $this->step15($steps);
        }
    }

    private function step15(int $steps): void
    {
        if ($steps > 15) {
            $this->step16($steps);
        } elseif ($steps < -15) {
            $this->step16($steps);
        } else {
            $this->step16($steps);
        }
    }

    private function step16(int $steps): void
    {
        if ($steps > 16) {
            $this->step17($steps);
        } elseif ($steps < -16) {
            $this->step17($steps);
        } else {
            $this->step17($steps);
        }
    }

    private function step17(int $steps): void
    {
        if ($steps > 17) {
            $this->step18($steps);
        } elseif ($steps < -17) {
            $this->step18($steps);
        } else {
            $this->step18($steps);
        }
    }

    private function step18(int $steps): void
    {
        if ($steps > 18) {
            $this->step19($steps);
        } elseif ($steps < -18) {
            $this->step19($steps);
        } else {
            $this->step19($steps);
        }
    }

    private function step19(int $steps): void
    {
        if ($steps > 19) {
            $this->step20($steps);
        } elseif ($steps < -19) {
            $this->step20($steps);
        } else {
            $this->step20($steps);
        }
    }

    private function step20(int $steps): void
    {
        if ($steps > 20) {
            $this->step21($steps);
        } elseif ($steps < -20) {
            $this->step21($steps);
        } else {
            $this->step21($steps);
        }
    }

    private function step21(int $steps): void
    {
        if ($steps > 21) {
            $this->step22($steps);
        } elseif ($steps < -21) {
            $this->step22($steps);
        } else {
            $this->step22($steps);
        }
    }

    private function step22(int $steps): void
    {
        if ($steps > 22) {
            $this->step23($steps);
        } elseif ($steps < -22) {
            $this->step23($steps);
        } else {
            $this->step23($steps);
        }
    }

    private function step23(int $steps): void
    {
        if ($steps > 23) {
            $this->step24($steps);
        } elseif ($steps < -23) {
            $this->step24($steps);
        } else {
            $this->step24($steps);
        }
    }

    private function step24(int $steps): void
    {
        if ($steps > 0) {
            throw new \LogicException();
        }
    }
}

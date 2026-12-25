<?php
namespace Agreed\Missingreturns;
interface Dec {
    /** @param null|object $subject
     * @return $this */
    public function set($subject);
    /** @return $this */
    public function plain();
    /** @return int */
    public function num();
}
class Sel { public int $n = 1; }
class A extends Sel implements Dec {
    /** @var Sel */
    protected $subject;
    /**
     * @param Sel $select
     */
    public function set($select)
    {
        $this->subject = $select;
    }
    public function plain()
    {
        if (rand()) {
            $this->n = 5;
        } elseif (rand() > 4) {
            $this->n = 6;
        } else {
            return $this;
        }
    }
    public function num()
    {
        if (rand()) {
            $this->n = 5;
        }
    }
}
class B implements Dec {
    /** @param Sel $subject */
    public function set($subject)
    {
        echo 1;
    }
    /** Text. */
    public function plain()
    {
        foreach ([1, 2] as $x) {
            echo $x;
        }
    }
    public function num()
    {
        switch (rand()) {
            case 1:
                return 1;
            case 2:
                echo 2;
                break;
            default:
                echo 3;
        }
    }
}
/** @return int */
function f(int $x) {
    try {
        echo 1;
    } catch (\Exception $e) {
        echo 2;
    } finally {
        echo 3;
    }
}
/** @return int */
function g(int $x) {
    if ($x > 3) {
        if ($x > 5) {
            echo 1;
        } else {
            echo 2;
        }
    } else {
        while ($x < 2) {
            $x++;
        }
    }
}
function h(int $x): int {
    if ($x > 3) {
        echo 4;
    } else {
        echo 5;
    }
}
/** @return int */
function i(int $x) {
    if ($x > 3) {
        return 4;
    } else {
    }
}
/** @return int */
function j(int $x) {
    {
        echo 4;
    }
}
$c = /** @return int */ function (int $x): int {
    if ($x) {
        echo 1;
    } else {
        echo 2;
    }
};

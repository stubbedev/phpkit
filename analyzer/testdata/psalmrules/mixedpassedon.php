<?php
namespace MixedPassedOn;
final class Reader
{
    private function isGet(\ReflectionMethod $m): bool { return !$m->isStatic(); }
    public function both(mixed $r): bool
    {
        $both = $r->getMethod('a');
        if ($both && $this->isGet($both)) {
            return true;
        }
        return false;
    }
    public function used(mixed $r): mixed
    {
        $used = $r->getMethod('a');
        if ($used && $this->isGet($used)) {
            return true;
        }
        return $used;
    }
    public function alone(mixed $r): bool
    {
        $alone = $r->getMethod('a');
        if ($this->isGet($alone)) {
            return true;
        }
        return false;
    }
    public function either(mixed $r): bool
    {
        $either = $r->getMethod('a');
        if (!$either || !$this->isGet($either)) {
            return true;
        }
        return false;
    }
    public function checked(mixed $r): bool
    {
        $checked = $r->getMethod('a');
        if (!$checked instanceof \ReflectionMethod || !$this->isGet($checked)) {
            return true;
        }
        return false;
    }
}

<?php
namespace Agreed\Askedusers;
interface Aware { public function c(): object; }
trait Tr { public ?object $o = null;
 public function get(): object { if ($this instanceof Aware) { return $this; } throw new \BadMethodCallException('x'); }
 public function ask(): int { if (!$this instanceof Aware) { echo 1; return 2; } echo 2; return 1; }
}
final class A implements Aware { use Tr; public function c(): object { return $this; } }
class C implements Aware { public ?object $o = null; public function c(): object { return $this; }
 public function get(): object { if ($this instanceof Aware) { return $this; } throw new \BadMethodCallException('x'); } }
trait Asking {
 public function get(): int { if ($this instanceof Aware) { echo 1; } echo 2; return 1; }
 public function neg(): int { if (!$this instanceof Aware) { echo 1; } echo 2; return 1; }
 public function never(): int { if ($this instanceof \Countable) { echo 1; } echo 2; return 1; }
 public function self(): int { if ($this instanceof self) { echo 1; } echo 2; return 1; }
 public function name(): int { if ($this instanceof Asker) { echo 1; } echo 2; return 1; }
 public function and(int $i): int { if ($i > 1 && $this instanceof Asker) { echo 1; } echo 2; return $this instanceof Asker ? 1 : 3; }
}
final class Asker implements Aware { use Asking; public function c(): object { return $this; } }
trait Labelled
{
    public function label(?string $given): string
    {
        $prefix = self::PREFIX;
        $value = $this->value;
        if ($this instanceof LabelledCount) {
            $extra = 1;
            return $prefix . $this->describe();
        }
        if ($given === null) {
            return $this->describe();
        }

        return $prefix . $given . $value;
    }
}

final class LabelledCount
{
    use Labelled;

    private const PREFIX = 'count';
    private int $value = 1;

    private function describe(): string
    {
        return 'n' . $this->value;
    }
}

final class LabelledName
{
    use Labelled;

    private const PREFIX = 'name';
    private string $value = '';

    /** @return non-empty-string */
    private function describe(): string
    {
        return 'name' . $this->value;
    }
}

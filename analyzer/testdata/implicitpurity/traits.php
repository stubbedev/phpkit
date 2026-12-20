<?php
namespace App\TraitCalls;

final class Box {
    public static function value(): int { return 1; }
    public function get(): int { return 2; }
}

trait Helper {
    public static function tvalue(): int { return 3; }
    public function tget(): int { return 4; }
    private function priv(): int { return 5; }
    public function loud(): int { echo 1; return 6; }

    public function callsFromTrait(Box $b): void {
        Box::value();
        $b->get();
        self::tvalue();
        $this->tget();
        $this->priv();
        static::tvalue();
    }
}

final class User {
    use Helper;

    public function run(): void {
        self::tvalue();
        $this->tget();
        $this->priv();
        User::tvalue();
    }
}

final class Other {
    use Helper;
}

function f(User $u, Other $o): void {
    $u->tget();
    User::tvalue();
    $o->tget();
    $u->loud();
}

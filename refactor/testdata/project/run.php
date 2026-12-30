<?php

declare(strict_types=1);

spl_autoload_register(static function (string $class): void {
    $path = __DIR__ . '/src/' . str_replace('\\', '/', substr($class, 4)) . '.php';
    if (is_file($path)) {
        require $path;
    }
});
require __DIR__ . '/src/functions.php';

use App\Expressions;
use App\Models\Admin;
use App\Models\Level;
use App\Models\User;
use App\Point;
use App\Statements;
use App\Support\Labels;
use App\Tricky;

$out = [];
$expressions = new Expressions(3);
$out[] = $expressions->sum(4, 5);
$out[] = $expressions->order();
$out[] = $expressions->conditional(null);
$out[] = $expressions->conditional('x');
$out[] = $expressions->closures([1, 2, 3]);
$out[] = $expressions->sorted([3, 1, 2]);
$out[] = $expressions->described('a');
$out[] = $expressions->quoted();
$statements = new Statements();
$out[] = $statements->total([1, 2, 3]);
$out[] = $statements->first(['b' => 2, 'a' => 1]);
$out[] = $statements->early(-1);
$out[] = $statements->early(4);
$out[] = $statements->level(Level::Low);
$out[] = $statements->level(Level::High);
$out[] = $statements->code(2);
$out[] = $statements->code(9);
$out[] = $statements->word('one');
$out[] = $statements->word('ten');
$out[] = Statements::doubled(6);
$user = new User('Ada', 36);
$out[] = $user->label();
$out[] = $user->greeting('Hi');
$out[] = (new Admin('Bob', 40, ['all']))->describe();
$out[] = (new Admin('Bob', 40, ['all']))->rights();
$out[] = (new Labels())->of($user);
$out[] = App\average([1, 2, 3, 6]);
$out[] = App\shout('hey');
$out[] = App\twice(4);
$point = new Point(1, 2, 'p');
$out[] = array_values((array) $point);
$out[] = array_values((array) $point->moved(3));
$tricky = new Tricky();
$out[] = $tricky->all();
$out[] = $tricky->log;
var_dump($out);

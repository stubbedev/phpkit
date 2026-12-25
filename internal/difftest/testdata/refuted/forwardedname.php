<?php

use Illuminate\Support\Collection;
use Illuminate\Support\HigherOrderCollectionProxy;

$item = new class {
    public function __get(string $name): string
    {
        return 'read '.$name;
    }

    public function __call(string $name, array $arguments): string
    {
        return 'called '.$name;
    }
};
$proxied = (new Collection([$item]))->map;
foreach (['resource', 'getRelation', 'name'.random_int(0, PHP_INT_MAX)] as $name) {
    if ($proxied->{$name}->all() !== ['read '.$name] || $proxied->{$name}('any')->all() !== ['called '.$name]) {
        return false;
    }
}

return $proxied::class === HigherOrderCollectionProxy::class;

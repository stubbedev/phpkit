<?php
namespace Agreed\Provenmembers;
class Model { public function getKey(): string { return ''; } }
class Plain {}
class Holder { /** @var mixed */ public $resource; /** @var object */ public $any;
 public function joined(): string
 {
     if (!($this->resource instanceof Model || method_exists($this->resource, 'getKey'))) { return ''; }
     return gettype($this->resource->getKey());
 }
 public function swapped(): string
 {
     if (!(method_exists($this->any, 'getKey') || $this->any instanceof Model)) { return ''; }
     return gettype($this->any->getKey());
 }
 public function undeclared(): string
 {
     if (!($this->any instanceof Plain || method_exists($this->any, 'getKey'))) { return ''; }
     return gettype($this->any->getKey());
 }
}
class Template { public function __construct() {} }
function assigned(Template $t, ?string $user): void
{
    foreach (['user' => $user, 'base' => 1] as $k => $v) {
        if ($v !== null && property_exists($t, $k)) {
            try { $t->$k = $v; } catch (\TypeError) {}
        }
        $t->$k = $v;
    }
}
function replaced(Template $t, Template $other): void
{
    foreach (['user', 'base'] as $k) {
        if (property_exists($t, $k)) { $t->$k = 1; $t = $other; $t->$k = 1; }
        if (property_exists($t, $k)) { $k = 'other'; $t->$k = 1; }
    }
}

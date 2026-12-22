<?php
namespace Vivifiedshapes;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
interface App { public function x(): void; }
class St { public $routes = []; public array $r = []; public ?array $n = null; public App $app; public int $mark = 0; public $untyped; }
/** @param array<string, array<int>> $gen */
function w(St $s, App $app, array $any, array $gen, int $i, string $k, ?array $na, $m): void {
    $d = []; $d['a']['b'] = 1; show($d);
    $d['a']['c'] = 1; show($d);
    $d['z']['c']['e'] = 1; show($d);
    $e = []; $e[$k]['b'] = 1; show($e);
    $e2 = ['x' => 1]; $e2['y']['b'] = 1; show($e2);
    $e3 = [1]; $e3['y'][] = 1; show($e3);
    $e4 = [1]; $e4[][] = 1; show($e4);
    $e5 = []; $e5[][] = 1; show($e5);
    $e6['a']['b']['c'] = 1; show($e6);
    $e7 = null; $e7['a']['b'] = 1; show($e7);
    $app['config']['x'] = 1;
    $s->routes[$s->mark][] = 1;
    $s->routes['a']['b'] = 1;
    $s->r['a']['b'] = 1;
    $s->r['a'][] = 1;
    $s->app['config']['x'] = 1;
    $s->n['a']['b'] = 1;
    $s->untyped['a']['b'] = 1;
    $s->nope['a']['b'] = 1;
    $any['a']['b'] = 1;
    $any[$i][] = 1;
    $m['a']['b'] = 1;
    $i['a']['b'] = 1;
    $k['a']['b'] = 1;
    $z = []; $z['a'] ??= []; $z['b']['c'] ??= 1; show($z);
    $y = []; $y['b']['c'] .= 'x'; $y['q']['c']++; show($y);
    $q = []; foreach ($any as $v) { $q['a'][] = $v; } show($q);
    $q2 = []; foreach ($any as $v) { $q2[$v][] = $v; } show($q2);
    $q3 = []; if ($i) { $q3['a']['b'] = 1; } $q3['a']['c'] = 1; show($q3);
}

<?php
namespace UnknownTraits;
trait HasGone { use GoneT; }
class A1 { use HasGone; }
class A2 { use GoneU, HasGone; }
if (trait_exists(Guarded::class)) { class A3 { use Guarded; } }
trait Known {}
class A4 { use known; }
interface I1 { use GoneV; }
enum E1 { use GoneW; case A; }
$x = new class { use GoneX; };
trait Unused { use GoneY; }
/** @phpstan-require-extends GoneE */
trait RT { }
/** @phpstan-require-implements GoneI */
trait RI { }
/** @phpstan-require-extends GoneE */
class RC { }
/** @param-out GoneO $a */
function po(int &$a): void { $a = random_int(0, 1); }
class RU { use RT, RI; }

#!/usr/bin/env php
<?php
declare(strict_types=1, ticks=2);
namespace App\Models;
use A\B, C as D;
use function f\g, h;
use const X\{Y, Z as W,};
use N\{function a, const B, C};
use \Top\{Sub\Deep};
#[Attr(1, name: 2), Other] #[Third]
const ONE = 1, TWO = 2;
#[A] abstract class K extends \Base implements I, namespace\J {
    use T;
    use T1, T2 { T1::run insteadof T2; T2::run as protected ran; go as final; stop as halt; T1::class as public; }
    #[A] public const int FIRST = 1, SECOND = 2;
    const list = 1;
    var $old;
    public private(set) ?string $name = 'x', $other;
    protected(set) readonly A|B|(C&D)|null $id;
    #[A] public int $v { #[H] final get => $this->v; set(int $x) { $this->v = $x; } }
    abstract public int $w { &get; set; }
    #[A] public static function &make(#[P] public(set) readonly int $a = 1, self|int &...$rest): static { return new static; }
    abstract protected function none(array $a, callable $b, parent $c, iterable $d): never;
    function __construct(private $h = [1] { get => 1; }, & ...$all) {}
}
interface I extends A, B { const X = 1; }
trait T { }
enum Suit: string implements HasLabel { case Hearts = 'H'; #[A] case Spades = 'S'; const Wild = self::Spades; }
enum U { case One; case Two; }
final readonly class R {}
#[A] function &named(null|false|true $x, mixed $y, object $z, float|int|bool|string $n): void { static $a, $b = 1; global $c, $$d; }
$c = new #[A] readonly class(1, ...$x) extends B implements C { };
$d = new class {};
__halt_compiler();
data <?php here

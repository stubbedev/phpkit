<?php
namespace Reflectedtypes;
use function PHPStan\dumpType;
function f(\ReflectionUnionType $u, \ReflectionIntersectionType $i, \ReflectionClass $c, \ReflectionMethod $m, \ReflectionEnum $e, \ReflectionProperty $p, \ReflectionAttribute $a, \ReflectionFunction $fn, \ReflectionParameter $pa, \ReflectionClassConstant $cc, \ReflectionExtension $x, \ReflectionObject $o): void {
  dumpType($u->getTypes()); dumpType($i->getTypes());
  dumpType($c->getInterfaces()); dumpType($c->getTraits()); dumpType($c->getTraitNames()); dumpType($c->getTraitAliases()); dumpType($c->getInterfaceNames());
  dumpType($c->getMethods()); dumpType($c->getProperties()); dumpType($c->getConstants()); dumpType($c->getReflectionConstants());
  dumpType($c->getStaticProperties()); dumpType($c->getDefaultProperties());
  dumpType($m->getParameters()); dumpType($m->getStaticVariables()); dumpType($m->getClosureUsedVariables());
  dumpType($e->getCases());
  dumpType($p->getHooks());
  dumpType($a->getArguments());
  dumpType($fn->getParameters());
  dumpType($x->getFunctions()); dumpType($x->getClasses()); dumpType($x->getClassNames()); dumpType($x->getConstants()); dumpType($x->getINIEntries()); dumpType($x->getDependencies());
  dumpType($o->getProperties());
}

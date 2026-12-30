<?php
"a $b c"; "$a"; "{$a}{$b}"; "{$a} $b[0] $b[-1] $b[01] $b[-01] $b[-0] $b[0x1] $b[key] $b[$i] $b[99999999999999999999]$c";
"$a->b $a?->c ${d} ${e[1]} ${'f' . 1} {$g->h['i']->j()} \$x \{$k} $ {a} $l[0][1] $m->n->o";
b"x$a"; B"$a"; b'x'; `ls $dir {$x}`;
"{$a["b{$c}d"]} {$a[foo]} {$a::$b} {$f(1)}";
<<<EOT
plain
EOT;
<<<EOT
EOT;
<<<"EOT"
    a $x
      b {$y}
    {$z}

      
    c\n$w
    
    EOT . <<<'NOW'
  one
    two $a

  NOW;
b<<<EOT
	$a[0]$b
	x{$c}
	EOT;
f(<<<A
  {$a}
  A, <<<B
  x
  ${b}
  B);
<<<EOT
 a
 {$f(<<<IN
    deep $x
    IN)}
 EOT;

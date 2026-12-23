<?php

namespace Checks\Evaluated;

function evaluated(string $any, bool $flag): void
{
    eval('return 1 + 3;');
    eval($any);
    eval('class self {}');
    eval("\$a\x7Fb = 3;");
    eval('<?php echo 1;');
    eval('?><p><?php echo 1;');
    eval(<<<'PHP'
        function stop(): void
        {
            break;
        }
        PHP);
    $code = $flag ? 'return 1;' : 'return 1';
    eval($code);
    eval("return $any");
}

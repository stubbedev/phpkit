<?php
namespace Agreed\Windowsfunctions;
function f(): void {
    \Agreed\shown(com_create_guid());
    \Agreed\shown(\DB2_AUTOCOMMIT_ON);
    \Agreed\shown(db2_connect('a', 'b', 'c'));
    \Agreed\shown(wincache_ucache_get('a'));
    $c = db2_connect('a', 'b', 'c');
    if ($c) { $s = db2_prepare($c, 'x'); if ($s) { \Agreed\shown(db2_fetch_assoc($s)); \Agreed\shown(db2_execute($s, [])); } }
}

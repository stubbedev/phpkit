<?php
interface IfaceConst { public const A = 1; }
class IfaceConstChild implements IfaceConst { public const A = 2; }
interface IfaceConstInterface extends IfaceConst { public const A = 3; }

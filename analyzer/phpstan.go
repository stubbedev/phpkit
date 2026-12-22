package analyzer

import "iter"

const (
	idVariableUndefined                   = "variable.undefined"
	idClassNotFound                       = "class.notFound"
	idInterfaceNotFound                   = "interface.notFound"
	idTraitNotFound                       = "trait.notFound"
	idFunctionNotFound                    = "function.notFound"
	idMethodNotFound                      = "method.notFound"
	idStaticMethodNotFound                = "staticMethod.notFound"
	idPropertyNotFound                    = "property.notFound"
	idStaticPropertyNotFound              = "staticProperty.notFound"
	idClassConstantNotFound               = "classConstant.notFound"
	idConstantNotFound                    = "constant.notFound"
	idArgumentsCount                      = "arguments.count"
	idArgumentType                        = "argument.type"
	idReturnType                          = "return.type"
	idMethodNonObject                     = "method.nonObject"
	idStaticMethodNonObject               = "staticMethod.nonObject"
	idPropertyNonObject                   = "property.nonObject"
	idStaticPropertyNonObject             = "staticProperty.nonObject"
	idClassConstantNonObject              = "classConstant.nonObject"
	idVarTagNativeType                    = "varTag.nativeType"
	idPhpDocParseError                    = "phpDoc.parseError"
	idParameterUnresolvableType           = "parameter.unresolvableType"
	idReturnUnresolvableType              = "return.unresolvableType"
	idPropertyUnresolvableType            = "property.unresolvableType"
	idVarTagUnresolvableType              = "varTag.unresolvableType"
	idIgnoreUnmatched                     = "ignore.unmatched"
	idReturnMissing                       = "return.missing"
	idDeadCodeUnreachable                 = "deadCode.unreachable"
	idIfAlwaysTrue                        = "if.alwaysTrue"
	idIfAlwaysFalse                       = "if.alwaysFalse"
	idElseIfAlwaysTrue                    = "elseif.alwaysTrue"
	idElseIfAlwaysFalse                   = "elseif.alwaysFalse"
	idTernaryAlwaysTrue                   = "ternary.alwaysTrue"
	idTernaryAlwaysFalse                  = "ternary.alwaysFalse"
	idBooleanAndAlwaysTrue                = "booleanAnd.alwaysTrue"
	idBooleanAndAlwaysFalse               = "booleanAnd.alwaysFalse"
	idBooleanOrAlwaysTrue                 = "booleanOr.alwaysTrue"
	idBooleanOrAlwaysFalse                = "booleanOr.alwaysFalse"
	idBooleanAndLeftAlwaysTrue            = "booleanAnd.leftAlwaysTrue"
	idArrayValuesEmpty                    = "arrayValues.empty"
	idArrayValuesList                     = "arrayValues.list"
	idBooleanAndLeftAlwaysFalse           = "booleanAnd.leftAlwaysFalse"
	idBooleanAndRightAlwaysTrue           = "booleanAnd.rightAlwaysTrue"
	idBooleanAndRightAlwaysFalse          = "booleanAnd.rightAlwaysFalse"
	idBooleanOrLeftAlwaysTrue             = "booleanOr.leftAlwaysTrue"
	idBooleanOrLeftAlwaysFalse            = "booleanOr.leftAlwaysFalse"
	idBooleanOrRightAlwaysTrue            = "booleanOr.rightAlwaysTrue"
	idBooleanOrRightAlwaysFalse           = "booleanOr.rightAlwaysFalse"
	idBooleanNotAlwaysTrue                = "booleanNot.alwaysTrue"
	idBooleanNotAlwaysFalse               = "booleanNot.alwaysFalse"
	idIdenticalAlwaysTrue                 = "identical.alwaysTrue"
	idIdenticalAlwaysFalse                = "identical.alwaysFalse"
	idNotIdenticalAlwaysTrue              = "notIdentical.alwaysTrue"
	idNotIdenticalAlwaysFalse             = "notIdentical.alwaysFalse"
	idEqualAlwaysTrue                     = "equal.alwaysTrue"
	idEqualAlwaysFalse                    = "equal.alwaysFalse"
	idNotEqualAlwaysTrue                  = "notEqual.alwaysTrue"
	idNotEqualAlwaysFalse                 = "notEqual.alwaysFalse"
	idInstanceofAlwaysTrue                = "instanceof.alwaysTrue"
	idInstanceofAlwaysFalse               = "instanceof.alwaysFalse"
	idFunctionAlreadyNarrowed             = "function.alreadyNarrowedType"
	idFunctionImpossible                  = "function.impossibleType"
	idMethodAlreadyNarrowed               = "method.alreadyNarrowedType"
	idMethodImpossible                    = "method.impossibleType"
	idStaticMethodAlreadyNarrowed         = "staticMethod.alreadyNarrowedType"
	idStaticMethodImpossible              = "staticMethod.impossibleType"
	idMatchUnhandled                      = "match.unhandled"
	idMethodPrivate                       = "method.private"
	idMethodProtected                     = "method.protected"
	idStaticMethodPrivate                 = "staticMethod.private"
	idStaticMethodProtected               = "staticMethod.protected"
	idPropertyPrivate                     = "property.private"
	idPropertyProtected                   = "property.protected"
	idAssignPropertyPrivateSet            = "assign.propertyPrivateSet"
	idAssignPropertyProtectedSet          = "assign.propertyProtectedSet"
	idStaticPropertyPrivate               = "staticProperty.private"
	idStaticPropertyProtected             = "staticProperty.protected"
	idAssignStaticPropertyPrivateSet      = "assign.staticPropertyPrivateSet"
	idAssignStaticPropertyProtectedSet    = "assign.staticPropertyProtectedSet"
	idClassConstantPrivate                = "classConstant.private"
	idClassConstantProtected              = "classConstant.protected"
	idStaticMethodNonStatic               = "staticMethod.nonStatic"
	idReadOnlyOutOfClass                  = "property.readOnlyAssignOutOfClass"
	idReadOnlyNotInConstructor            = "property.readOnlyAssignNotInConstructor"
	idAssignPropertyType                  = "assign.propertyType"
	idNewAbstract                         = "new.abstract"
	idNewInterface                        = "new.interface"
	idNewEnum                             = "new.enum"
	idNewNoConstructor                    = "new.noConstructor"
	idNewPrivateConstructor               = "new.privateConstructor"
	idNewProtectedConstructor             = "new.protectedConstructor"
	idChildParameterType                  = "method.childParameterType"
	idChildReturnType                     = "method.childReturnType"
	idParentMethodFinal                   = "method.parentMethodFinal"
	idExtendsFinalClass                   = "class.extendsFinalClass"
	idArgumentUnknown                     = "argument.unknown"
	idOffsetNotFound                      = "offsetAccess.notFound"
	idOffsetNonAccessible                 = "offsetAccess.nonOffsetAccessible"
	idBinaryOpInvalid                     = "binaryOp.invalid"
	idAssignOpInvalid                     = "assignOp.invalid"
	idEchoNonString                       = "echo.nonString"
	idPrintNonString                      = "print.nonString"
	idCastInt                             = "cast.int"
	idCastDouble                          = "cast.double"
	idCastString                          = "cast.string"
	idEncapsedStringPart                  = "encapsedStringPart.nonString"
	idGeneratorValueType                  = "generator.valueType"
	idGeneratorKeyType                    = "generator.keyType"
	idParameterPhpDocType                 = "parameter.phpDocType"
	idReturnPhpDocType                    = "return.phpDocType"
	idMissingGenerics                     = "missingType.generics"
	idMissingIterableValue                = "missingType.iterableValue"
	idMissingParameter                    = "missingType.parameter"
	idMissingReturn                       = "missingType.return"
	idMissingProperty                     = "missingType.property"
	idNewStatic                           = "new.static"
	idGenericsVariance                    = "generics.variance"
	idFunctionVoid                        = "function.void"
	idMethodVoid                          = "method.void"
	idStaticMethodVoid                    = "staticMethod.void"
	idCallableVoid                        = "callable.void"
	idReturnVoid                          = "return.void"
	idReturnEmpty                         = "return.empty"
	idReturnNever                         = "return.never"
	idParameterNotFound                   = "parameter.notFound"
	idSmallerAlwaysTrue                   = "smaller.alwaysTrue"
	idSmallerAlwaysFalse                  = "smaller.alwaysFalse"
	idSmallerOrEqualAlwaysTrue            = "smallerOrEqual.alwaysTrue"
	idSmallerOrEqualAlwaysFalse           = "smallerOrEqual.alwaysFalse"
	idGreaterAlwaysTrue                   = "greater.alwaysTrue"
	idGreaterAlwaysFalse                  = "greater.alwaysFalse"
	idGreaterOrEqualAlwaysTrue            = "greaterOrEqual.alwaysTrue"
	idGreaterOrEqualAlwaysFalse           = "greaterOrEqual.alwaysFalse"
	idForeachNonIterable                  = "foreach.nonIterable"
	idCallableNonCallable                 = "callable.nonCallable"
	idThrowNotThrowable                   = "throw.notThrowable"
	idUnaryOpInvalid                      = "unaryOp.invalid"
	idEqualInvalid                        = "equal.invalid"
	idNotEqualInvalid                     = "notEqual.invalid"
	idSmallerInvalid                      = "smaller.invalid"
	idSmallerOrEqualInvalid               = "smallerOrEqual.invalid"
	idGreaterInvalid                      = "greater.invalid"
	idGreaterOrEqualInvalid               = "greaterOrEqual.invalid"
	idSpaceshipInvalid                    = "spaceship.invalid"
	idNullCoalesceVariable                = "nullCoalesce.variable"
	idNullCoalesceOffset                  = "nullCoalesce.offset"
	idNullCoalesceExpr                    = "nullCoalesce.expr"
	idParameterDefaultValue               = "parameter.defaultValue"
	idPropertyDefaultValue                = "property.defaultValue"
	idArgumentTemplateType                = "argument.templateType"
	idGenericsNotSubtype                  = "generics.notSubtype"
	idOffsetInvalidOffset                 = "offsetAccess.invalidOffset"
	idClassMissingExtends                 = "class.missingExtends"
	idClassMissingImplements              = "class.missingImplements"
	idClassDisallowedSubtype              = "class.disallowedSubtype"
	idInterfaceDisallowedSubtype          = "interface.disallowedSubtype"
	idEnumDisallowedSubtype               = "enum.disallowedSubtype"
	idFunctionResultUnused                = "function.resultUnused"
	idFunctionResultDiscarded             = "function.resultDiscarded"
	idMethodResultDiscarded               = "method.resultDiscarded"
	idStaticResultDiscarded               = "staticMethod.resultDiscarded"
	idCallableResultDiscarded             = "callable.resultDiscarded"
	idFunctionInVoidCast                  = "function.inVoidCast"
	idMethodInVoidCast                    = "method.inVoidCast"
	idStaticMethodInVoidCast              = "staticMethod.inVoidCast"
	idCallableInVoidCast                  = "callable.inVoidCast"
	idAttributeTarget                     = "attribute.target"
	idTraitUnused                         = "trait.unused"
	idReturnUnusedType                    = "return.unusedType"
	idNullsafeNeverNull                   = "nullsafe.neverNull"
	idGenericsLessTypes                   = "generics.lessTypes"
	idMethodResultUnused                  = "method.resultUnused"
	idStaticMethodResultUnused            = "staticMethod.resultUnused"
	idNewResultUnused                     = "new.resultUnused"
	idExprResultUnused                    = "expr.resultUnused"
	idCatchNeverThrown                    = "catch.neverThrown"
	idCatchAlreadyCaught                  = "catch.alreadyCaught"
	idTypeAliasCircular                   = "typeAlias.circular"
	idThrowsUnusedType                    = "throws.unusedType"
	idThrowsNotThrowable                  = "throws.notThrowable"
	idThrowsVoid                          = "throws.void"
	idPropertyGetHookNoRead               = "propertyGetHook.noRead"
	idImpureFunctionCall                  = "impure.functionCall"
	idImpureMethodCall                    = "impure.methodCall"
	idParameterImplicitlyNullable         = "parameter.implicitlyNullable"
	idNullCoalesceProperty                = "nullCoalesce.property"
	idNullCoalesceInitializedProperty     = "nullCoalesce.initializedProperty"
	idIssetVariable                       = "isset.variable"
	idIssetOffset                         = "isset.offset"
	idIssetProperty                       = "isset.property"
	idIssetInitializedProperty            = "isset.initializedProperty"
	idIssetExpr                           = "isset.expr"
	idEmptyVariable                       = "empty.variable"
	idEmptyOffset                         = "empty.offset"
	idEmptyProperty                       = "empty.property"
	idEmptyInitializedProperty            = "empty.initializedProperty"
	idEmptyExpr                           = "empty.expr"
	idInstanceofInvalidExprType           = "instanceof.invalidExprType"
	idVarTagVariableNotFound              = "varTag.variableNotFound"
	idVarTagDifferentVariable             = "varTag.differentVariable"
	idGenericsRequiredTypeAfterOptional   = "generics.requiredTypeAfterOptional"
	idPropertyPhpDocType                  = "property.phpDocType"
	idPropertyOnlyWritten                 = "property.onlyWritten"
	idPropertyUnused                      = "property.unused"
	idPropertyNeverRead                   = "property.neverRead"
	idPropertyOnlyRead                    = "property.onlyRead"
	idPropertyNeverWritten                = "property.neverWritten"
	idGenericsNotGeneric                  = "generics.notGeneric"
	idGenericsMoreTypes                   = "generics.moreTypes"
	idOffsetNonArray                      = "offsetAccess.nonArray"
	idOffsetAssignDim                     = "offsetAssign.dimType"
	idOffsetAssignValue                   = "offsetAssign.valueType"
	idGenericsNotCompatible               = "generics.notCompatible"
	idRegexpPattern                       = "regexp.pattern"
	idStaticAsymmetricVisibility          = "property.staticAsymmetricVisibility"
	idUnsetOffset                         = "unset.offset"
	idForeachEmptyArray                   = "foreach.emptyArray"
	idArrayUnpackNonIterable              = "arrayUnpacking.nonIterable"
	idArgumentUnpackNonIterable           = "argument.unpackNonIterable"
	idArgumentUnresolvableType            = "argument.unresolvableType"
	idAssignUnused                        = "assign.unused"
	idAssignOverwritten                   = "assign.overwritten"
	idPreIncType                          = "preInc.type"
	idPostIncType                         = "postInc.type"
	idPreDecType                          = "preDec.type"
	idPostDecType                         = "postDec.type"
	idMagicOutOfClass                     = "magicConstant.outOfClass"
	idMagicOutOfTrait                     = "magicConstant.outOfTrait"
	idMagicOutOfFunction                  = "magicConstant.outOfFunction"
	idMagicOutOfNamespace                 = "magicConstant.outOfNamespace"
	idBooleanAndResultUnused              = "booleanAnd.resultUnused"
	idBooleanOrResultUnused               = "booleanOr.resultUnused"
	idLogicalAndResultUnused              = "logicalAnd.resultUnused"
	idLogicalOrResultUnused               = "logicalOr.resultUnused"
	idLogicalXorResultUnused              = "logicalXor.resultUnused"
	idTernaryResultUnused                 = "ternary.resultUnused"
	idMatchAlwaysTrue                     = "match.alwaysTrue"
	idMatchAlwaysFalse                    = "match.alwaysFalse"
	idArrayInvalidKey                     = "array.invalidKey"
	idArrayUnpackStringOffset             = "arrayUnpacking.stringOffset"
	idEnumConstructor                     = "enum.constructor"
	idEnumDestructor                      = "enum.destructor"
	idEnumMagicMethod                     = "enum.magicMethod"
	idEnumDebugInfoNotSupported           = "enum.debugInfoNotSupported"
	idEnumMethodRedeclaration             = "enum.methodRedeclaration"
	idEnumSerializable                    = "enum.serializable"
	idEnumDuplicateValue                  = "enum.duplicateValue"
	idClassExtendsEnum                    = "class.extendsEnum"
	idClassExtendsInterface               = "class.extendsInterface"
	idClassExtendsTrait                   = "class.extendsTrait"
	idClassImplementsClass                = "classImplements.class"
	idClassImplementsTrait                = "classImplements.trait"
	idClassImplementsEnum                 = "classImplements.enum"
	idEnumImplementsClass                 = "enumImplements.class"
	idEnumImplementsTrait                 = "enumImplements.trait"
	idEnumImplementsEnum                  = "enumImplements.enum"
	idInterfaceExtendsClass               = "interfaceExtends.class"
	idInterfaceExtendsTrait               = "interfaceExtends.trait"
	idInterfaceExtendsEnum                = "interfaceExtends.enum"
	idTraitUseClass                       = "traitUse.class"
	idTraitUseInterface                   = "traitUse.interface"
	idTraitUseEnum                        = "traitUse.enum"
	idClassReadOnly                       = "class.readOnly"
	idClassNonReadOnly                    = "class.nonReadOnly"
	idClassDuplicateMethod                = "class.duplicateMethod"
	idClassDuplicateProperty              = "class.duplicateProperty"
	idClassDuplicateConstant              = "class.duplicateConstant"
	idEnumDuplicateMethod                 = "enum.duplicateMethod"
	idEnumDuplicateConstant               = "enum.duplicateConstant"
	idEnumDuplicateEnumCase               = "enum.duplicateEnumCase"
	idInterfaceDuplicateMethod            = "interface.duplicateMethod"
	idInterfaceDuplicateConstant          = "interface.duplicateConstant"
	idInterfaceDuplicateProperty          = "interface.duplicateProperty"
	idTraitDuplicateMethod                = "trait.duplicateMethod"
	idTraitDuplicateProperty              = "trait.duplicateProperty"
	idTraitDuplicateConstant              = "trait.duplicateConstant"
	idPropertyStatic                      = "property.static"
	idPropertyNonStatic                   = "property.nonStatic"
	idPropertyReadOnly                    = "property.readOnly"
	idPropertyReadWrite                   = "property.readWrite"
	idPropertyNotReadable                 = "property.notReadable"
	idPropertyNotWritable                 = "property.notWritable"
	idPropertyVisibility                  = "property.visibility"
	idPropertySetVisibility               = "property.setVisibility"
	idPropertyNativeType                  = "property.nativeType"
	idPropertyMissingNativeType           = "property.missingNativeType"
	idPropertyExtraNativeType             = "property.extraNativeType"
	idPropertyParentPropertyFinal         = "property.parentPropertyFinal"
	idClassConstantFinal                  = "classConstant.final"
	idClassConstantNonFinal               = "classConstant.nonFinal"
	idClassConstantVisibility             = "classConstant.visibility"
	idClassConstantNativeType             = "classConstant.nativeType"
	idClassConstantMissingNativeType      = "classConstant.missingNativeType"
	idClassConstantValue                  = "classConstant.value"
	idAssignPropertyReadOnly              = "assign.propertyReadOnly"
	idPropertyWriteOnly                   = "property.writeOnly"
	idPropertySetHookNativeParameterType  = "propertySetHook.nativeParameterType"
	idClassConstantOnTrait                = "classConstant.onTrait"
	idClassConstantNameType               = "classConstant.nameType"
	idClassDeprecatedAttribute            = "class.deprecatedAttribute"
	idEnumDeprecatedAttribute             = "enum.deprecatedAttribute"
	idInterfaceDeprecatedAttribute        = "interface.deprecatedAttribute"
	idTraitDeprecatedAttribute            = "trait.deprecatedAttribute"
	idClassAllowDynamicPropertiesReadonly = "class.allowDynamicPropertiesReadonly"
	idEnumAllowDynamicProperties          = "enum.allowDynamicProperties"
	idInterfaceAllowDynamicProperties     = "interface.allowDynamicProperties"
	idTraitAllowDynamicProperties         = "trait.allowDynamicProperties"
	idClassConstantOverrideAttribute      = "classConstant.overrideAttribute"
	idEnumCaseOverrideAttribute           = "enum.caseOverrideAttribute"
	idPropertyOverrideAttribute           = "property.overrideAttribute"
	idAttributeNonRepeatable              = "attribute.nonRepeatable"
	idAttributeNotAttribute               = "attribute.notAttribute"
	idArgumentNamedNotSupported           = "argument.namedNotSupported"
	idArgumentMissing                     = "argument.missing"
	idArgumentDuplicate                   = "argument.duplicate"
	idArgumentNamed                       = "argument.named"
	idParameterRequiredAfterOptional      = "parameter.requiredAfterOptional"
	idCastDeprecated                      = "cast.deprecated"
	idBacktickDeprecated                  = "backtick.deprecated"
	idFinallyDeprecatedReturn             = "finally.deprecatedReturn"
	idFinallyExitPoint                    = "finally.exitPoint"
	idClassSerializable                   = "class.serializable"
	idMethodTentativeReturnType           = "method.tentativeReturnType"
	idMethodFinalPrivate                  = "method.finalPrivate"
	idArgumentUnused                      = "argument.unused"
	idCloneNonObject                      = "clone.nonObject"
	idPipeByRef                           = "pipe.byRef"
	idParameterUnresolvableNativeType     = "parameter.unresolvableNativeType"
	idAttributeNotFound                   = "attribute.notFound"
	idAttributeNoConstructor              = "attribute.noConstructor"
	idAttributeConstructorNotPublic       = "attribute.constructorNotPublic"
	idPropertyOverride                    = "property.override"
	idClassConstantOverride               = "classConstant.override"
	idEnumCaseOverride                    = "enum.caseOverride"
	idPropertyAssignByRef                 = "property.assignByRef"
	idReturnUnresolvableNativeType        = "return.unresolvableNativeType"
	idPropertyUnresolvableNativeType      = "property.unresolvableNativeType"
	idReadOnlyNotOnThis                   = "property.readOnlyAssignNotOnThis"
	idAssignUnusedFlow                    = "assign.unusedFlow"
	idVariableUnused                      = "variable.unused"
	idAssignRedundant                     = "assign.redundant"
	idPreIncUnused                        = "preInc.unused"
	idPostIncUnused                       = "postInc.unused"
	idPreDecUnused                        = "preDec.unused"
	idPostDecUnused                       = "postDec.unused"
	idPreIncOverwritten                   = "preInc.overwritten"
	idPostIncOverwritten                  = "postInc.overwritten"
	idPreDecOverwritten                   = "preDec.overwritten"
	idPostDecOverwritten                  = "postDec.overwritten"
	idPreIncUnusedFlow                    = "preInc.unusedFlow"
	idPostIncUnusedFlow                   = "postInc.unusedFlow"
	idPreDecUnusedFlow                    = "preDec.unusedFlow"
	idPostDecUnusedFlow                   = "postDec.unusedFlow"
	idForeachUnusedValue                  = "foreach.unusedValue"
	idForeachValueOverwritten             = "foreach.valueOverwritten"
	idForeachUnusedValueFlow              = "foreach.unusedValueFlow"
	idForeachUnusedKey                    = "foreach.unusedKey"
	idForeachKeyOverwritten               = "foreach.keyOverwritten"
	idForeachUnusedKeyFlow                = "foreach.unusedKeyFlow"
	idCatchUnusedVariableFlow             = "catch.unusedVariableFlow"
	idArrayUnusedOffset                   = "array.unusedOffset"
	idArrayOffsetOverwritten              = "array.offsetOverwritten"
	idArrayUnusedOffsetFlow               = "array.unusedOffsetFlow"
	idForeachValueOverwrite               = "foreach.valueOverwrite"
	idForeachKeyOverwrite                 = "foreach.keyOverwrite"
	idForVariableOverwrite                = "for.variableOverwrite"
	idParameterMissing                    = "parameter.missing"
	idParameterByRef                      = "parameter.byRef"
	idParameterNotByRef                   = "parameter.notByRef"
	idParameterNotOptional                = "parameter.notOptional"
	idParameterNotVariadic                = "parameter.notVariadic"
	idParameterVariadic                   = "parameter.variadic"
	idMethodStatic                        = "method.static"
	idMethodNonStatic                     = "method.nonStatic"
	idMethodAbstractOverridingNonAbstract = "method.abstractOverridingNonAbstract"
	idMethodReturnByRef                   = "method.returnByRef"
	idMethodVisibility                    = "method.visibility"
)

type identifier struct {
	name  string
	codes []Code
}

var (
	undefinedVariable = []Code{UndefinedVariable, PossiblyUndefinedVariable}
	nonExistentClass  = []Code{NonExistentClass}
	nonExistentMethod = []Code{NonExistentMethod, NonExistentMagicMethod}
	nonExistentProp   = []Code{NonExistentProperty}
	argumentCount     = []Code{TooFewArguments, TooManyArguments}
	argumentType      = []Code{InvalidArgument, PossiblyInvalidArgument, UncastableArrayValues}
	returnType        = []Code{InvalidReturnStatement, PossiblyInvalidReturnStatement}
	methodOnNonObject = []Code{NullMethodCall, PossiblyNullMethodCall, InvalidMethodCall, PossiblyInvalidMethodCall, MixedMethodCall}
	readOnNonObject   = []Code{NullPropertyAccess, PossiblyNullPropertyAccess, InvalidPropertyAccess, PossiblyInvalidPropertyAccess, MixedPropertyAccess}
	invalidDocblock   = []Code{InvalidDocblock}
)

var phpstanIdentifiers = []identifier{
	{idVariableUndefined, undefinedVariable},
	{idClassNotFound, nonExistentClass},
	{idInterfaceNotFound, nonExistentClass},
	{idTraitNotFound, nonExistentClass},
	{idFunctionNotFound, []Code{NonExistentFunction}},
	{idMethodNotFound, nonExistentMethod},
	{idStaticMethodNotFound, nonExistentMethod},
	{idPropertyNotFound, nonExistentProp},
	{idStaticPropertyNotFound, nonExistentProp},
	{idClassConstantNotFound, []Code{NonExistentClassConstant}},
	{idConstantNotFound, []Code{NonExistentConstant}},
	{idArgumentsCount, argumentCount},
	{idArgumentType, argumentType},
	{idReturnType, returnType},
	{idMethodNonObject, methodOnNonObject},
	{idStaticMethodNonObject, methodOnNonObject},
	{idPropertyNonObject, readOnNonObject},
	{idStaticPropertyNonObject, readOnNonObject},
	{idClassConstantNonObject, []Code{InvalidClassConstantFetch, PossiblyNullClassConstantFetch, MixedClassConstantFetch}},
	{idVarTagNativeType, []Code{MismatchingDocblockVarType}},
	{idPhpDocParseError, invalidDocblock},
	{idParameterUnresolvableType, invalidDocblock},
	{idReturnUnresolvableType, invalidDocblock},
	{idPropertyUnresolvableType, invalidDocblock},
	{idVarTagUnresolvableType, invalidDocblock},
	{idIgnoreUnmatched, []Code{UnusedPragma}},
	{idReturnMissing, []Code{MissingReturnStatement}},
	{idDeadCodeUnreachable, []Code{UnreachableCode}},
	{idIfAlwaysTrue, []Code{RedundantCondition}},
	{idIfAlwaysFalse, []Code{ImpossibleCondition}},
	{idElseIfAlwaysTrue, []Code{RedundantCondition}},
	{idElseIfAlwaysFalse, []Code{ImpossibleCondition}},
	{idTernaryAlwaysTrue, []Code{RedundantCondition}},
	{idTernaryAlwaysFalse, []Code{ImpossibleCondition}},
	{idBooleanAndAlwaysTrue, []Code{RedundantCondition}},
	{idBooleanAndAlwaysFalse, []Code{ImpossibleCondition}},
	{idBooleanOrAlwaysTrue, []Code{RedundantCondition}},
	{idBooleanOrAlwaysFalse, []Code{ImpossibleCondition}},
	{idBooleanAndLeftAlwaysTrue, []Code{RedundantCondition}},
	{idArrayValuesEmpty, []Code{ArrayValuesOfEmpty}},
	{idArrayValuesList, []Code{ArrayValuesOfList}},
	{idBooleanAndLeftAlwaysFalse, []Code{ImpossibleCondition}},
	{idBooleanAndRightAlwaysTrue, []Code{RedundantCondition}},
	{idBooleanAndRightAlwaysFalse, []Code{ImpossibleCondition}},
	{idBooleanOrLeftAlwaysTrue, []Code{RedundantCondition}},
	{idBooleanOrLeftAlwaysFalse, []Code{ImpossibleCondition}},
	{idBooleanOrRightAlwaysTrue, []Code{RedundantCondition}},
	{idBooleanOrRightAlwaysFalse, []Code{ImpossibleCondition}},
	{idBooleanNotAlwaysTrue, []Code{RedundantCondition}},
	{idBooleanNotAlwaysFalse, []Code{ImpossibleCondition}},
	{idIdenticalAlwaysTrue, []Code{RedundantCondition}},
	{idMatchAlwaysTrue, []Code{RedundantCondition}},
	{idIdenticalAlwaysFalse, []Code{ImpossibleCondition}},
	{idMatchAlwaysFalse, []Code{ImpossibleCondition}},
	{idNotIdenticalAlwaysTrue, []Code{RedundantCondition}},
	{idNotIdenticalAlwaysFalse, []Code{ImpossibleCondition}},
	{idEqualAlwaysTrue, []Code{RedundantCondition}},
	{idEqualAlwaysFalse, []Code{ImpossibleCondition}},
	{idNotEqualAlwaysTrue, []Code{RedundantCondition}},
	{idNotEqualAlwaysFalse, []Code{ImpossibleCondition}},
	{idInstanceofAlwaysTrue, []Code{RedundantCondition}},
	{idInstanceofAlwaysFalse, []Code{ImpossibleCondition}},
	{idFunctionAlreadyNarrowed, []Code{RedundantCondition}},
	{idFunctionImpossible, []Code{ImpossibleCondition}},
	{idMethodAlreadyNarrowed, []Code{RedundantCondition}},
	{idMethodImpossible, []Code{ImpossibleCondition}},
	{idStaticMethodAlreadyNarrowed, []Code{RedundantCondition}},
	{idStaticMethodImpossible, []Code{ImpossibleCondition}},
	{idMatchUnhandled, []Code{MatchNotExhaustive}},
	{idMethodPrivate, []Code{InaccessibleMethod}},
	{idMethodProtected, []Code{InaccessibleMethod}},
	{idStaticMethodPrivate, []Code{InaccessibleMethod}},
	{idStaticMethodProtected, []Code{InaccessibleMethod}},
	{idPropertyPrivate, []Code{InaccessibleProperty}},
	{idPropertyProtected, []Code{InaccessibleProperty}},
	{idAssignPropertyPrivateSet, []Code{InaccessibleProperty}},
	{idAssignPropertyProtectedSet, []Code{InaccessibleProperty}},
	{idStaticPropertyPrivate, []Code{InaccessibleProperty}},
	{idStaticPropertyProtected, []Code{InaccessibleProperty}},
	{idAssignStaticPropertyPrivateSet, []Code{InaccessibleProperty}},
	{idAssignStaticPropertyProtectedSet, []Code{InaccessibleProperty}},
	{idClassConstantPrivate, []Code{InaccessibleClassConstant}},
	{idClassConstantProtected, []Code{InaccessibleClassConstant}},
	{idStaticMethodNonStatic, []Code{StaticCallToInstanceMethod}},
	{idReadOnlyOutOfClass, []Code{ReadonlyPropertyWrite}},
	{idReadOnlyNotInConstructor, []Code{ReadonlyPropertyWrite}},
	{idReadOnlyNotOnThis, []Code{ReadonlyPropertyWrite}},
	{idAssignPropertyType, []Code{InvalidPropertyAssignmentValue, PossiblyInvalidPropertyAssignmentValue}},
	{idNewAbstract, []Code{AbstractInstantiation}},
	{idNewInterface, []Code{InterfaceInstantiation}},
	{idNewEnum, []Code{EnumInstantiation}},
	{idNewNoConstructor, []Code{TooManyArguments}},
	{idNewPrivateConstructor, []Code{InaccessibleMethod}},
	{idNewProtectedConstructor, []Code{InaccessibleMethod}},
	{idChildParameterType, []Code{IncompatibleParameterType, IncompatibleOverride}},
	{idChildReturnType, []Code{IncompatibleReturnType, IncompatibleOverride}},
	{idParentMethodFinal, []Code{OverrideFinalMethod}},
	{idExtendsFinalClass, []Code{ExtendFinalClass}},
	{idArgumentUnknown, []Code{InvalidNamedArgument}},
	{idOffsetNotFound, []Code{UndefinedArrayIndex, PossiblyUndefinedArrayIndex}},
	{idOffsetNonAccessible, []Code{InvalidArrayAccess, MixedArrayAccess}},
	{idBinaryOpInvalid, []Code{InvalidOperand}},
	{idAssignOpInvalid, []Code{InvalidOperand}},
	{idEchoNonString, []Code{ArrayToStringConversion, MixedConversion}},
	{idPrintNonString, []Code{ArrayToStringConversion, MixedConversion}},
	{idCastString, []Code{ArrayToStringConversion, MixedConversion}},
	{idCastInt, []Code{MixedConversion}},
	{idCastDouble, []Code{MixedConversion}},
	{idEncapsedStringPart, []Code{ArrayToStringConversion, MixedConversion}},
	{idGeneratorValueType, []Code{InvalidYield}},
	{idGeneratorKeyType, []Code{InvalidYield}},
	{idParameterPhpDocType, []Code{MismatchingDocblockParamType}},
	{idReturnPhpDocType, []Code{MismatchingDocblockReturnType}},
	{idMissingGenerics, []Code{MissingTemplateParameter, MissingTypeArguments}},
	{idMissingIterableValue, []Code{MissingIterableValueType}},
	{idMissingParameter, []Code{MissingParameterType}},
	{idMissingReturn, []Code{MissingReturnType}},
	{idMissingProperty, []Code{MissingPropertyType}},
	{idNewStatic, []Code{UnsafeNewStatic}},
	{idGenericsVariance, []Code{TemplateVarianceViolation}},
	{idFunctionVoid, []Code{VoidResultUsed}},
	{idMethodVoid, []Code{VoidResultUsed}},
	{idStaticMethodVoid, []Code{VoidResultUsed}},
	{idCallableVoid, []Code{VoidResultUsed}},
	{idReturnVoid, []Code{VoidReturnValue}},
	{idReturnEmpty, []Code{EmptyReturn}},
	{idReturnNever, []Code{NeverReturnStatement, MissingReturnStatement}},
	{idParameterNotFound, []Code{UnknownParamTag}},
	{idSmallerAlwaysTrue, []Code{RedundantCondition}},
	{idSmallerAlwaysFalse, []Code{ImpossibleCondition}},
	{idSmallerOrEqualAlwaysTrue, []Code{RedundantCondition}},
	{idSmallerOrEqualAlwaysFalse, []Code{ImpossibleCondition}},
	{idGreaterAlwaysTrue, []Code{RedundantCondition}},
	{idGreaterAlwaysFalse, []Code{ImpossibleCondition}},
	{idGreaterOrEqualAlwaysTrue, []Code{RedundantCondition}},
	{idGreaterOrEqualAlwaysFalse, []Code{ImpossibleCondition}},
	{idForeachNonIterable, []Code{InvalidIterator, PossiblyInvalidIterator, MixedIterator}},
	{idCallableNonCallable, []Code{InvalidFunctionCall, PossiblyInvalidFunctionCall}},
	{idThrowNotThrowable, []Code{InvalidThrow, PossiblyInvalidThrow}},
	{idUnaryOpInvalid, []Code{InvalidUnaryOperand}},
	{idEqualInvalid, []Code{InvalidComparison}},
	{idNotEqualInvalid, []Code{InvalidComparison}},
	{idSmallerInvalid, []Code{InvalidComparison}},
	{idSmallerOrEqualInvalid, []Code{InvalidComparison}},
	{idGreaterInvalid, []Code{InvalidComparison}},
	{idGreaterOrEqualInvalid, []Code{InvalidComparison}},
	{idSpaceshipInvalid, []Code{InvalidComparison}},
	{idNullCoalesceVariable, []Code{NonNullableCoalesce, ImpossibleCoalesce}},
	{idNullCoalesceOffset, []Code{NonNullableCoalesce, AbsentCoalescedOffset, ImpossibleCoalesce}},
	{idNullCoalesceExpr, []Code{NonNullableCoalesce, ImpossibleCoalesce}},
	{idParameterDefaultValue, []Code{InvalidParamDefault}},
	{idPropertyDefaultValue, []Code{InvalidPropertyDefault}},
	{idArgumentTemplateType, []Code{UnresolvableTemplate}},
	{idGenericsNotSubtype, []Code{TemplateArgumentOutOfBound, AliasTypeArgumentOutOfBound}},
	{idOffsetInvalidOffset, []Code{InvalidArrayOffset, PossiblyInvalidArrayOffset}},
	{idArrayInvalidKey, []Code{InvalidArrayOffset, PossiblyInvalidArrayOffset}},
	{idClassMissingExtends, []Code{MissingRequiredAncestor}},
	{idClassMissingImplements, []Code{MissingRequiredAncestor}},
	{idClassDisallowedSubtype, []Code{DisallowedSubtype}},
	{idInterfaceDisallowedSubtype, []Code{DisallowedSubtype}},
	{idEnumDisallowedSubtype, []Code{DisallowedSubtype}},
	{idFunctionResultUnused, []Code{UnusedPureResult}},
	{idMethodResultUnused, []Code{UnusedPureResult}},
	{idStaticMethodResultUnused, []Code{UnusedPureResult}},
	{idNewResultUnused, []Code{UnusedPureResult}},
	{idExprResultUnused, []Code{UnusedPureResult, UnusedExpression}},
	{idImpureFunctionCall, []Code{ImpureFunctionCall}},
	{idImpureMethodCall, []Code{ImpureFunctionCall}},
	{idFunctionResultDiscarded, []Code{DiscardedResult}},
	{idMethodResultDiscarded, []Code{DiscardedResult}},
	{idStaticResultDiscarded, []Code{DiscardedResult}},
	{idCallableResultDiscarded, []Code{DiscardedResult}},
	{idFunctionInVoidCast, []Code{UselessVoidCast}},
	{idMethodInVoidCast, []Code{UselessVoidCast}},
	{idStaticMethodInVoidCast, []Code{UselessVoidCast}},
	{idCallableInVoidCast, []Code{UselessVoidCast}},
	{idAttributeTarget, []Code{InvalidNoDiscard, InvalidAttributeTarget}},
	{idTraitUnused, []Code{TraitUnused}},
	{idReturnUnusedType, []Code{TooWideReturnType}},
	{idNullsafeNeverNull, []Code{UnnecessaryNullsafe}},
	{idGenericsLessTypes, []Code{IncompleteTypeArguments}},
	{idCatchNeverThrown, []Code{DeadCatch}},
	{idCatchAlreadyCaught, []Code{AlreadyCaught}},
	{idTypeAliasCircular, []Code{CircularTypeAlias}},
	{idThrowsUnusedType, []Code{TooWideThrowsType}},
	{idThrowsNotThrowable, []Code{InvalidThrowsTag}},
	{idThrowsVoid, []Code{ThrowsVoidViolated}},
	{idPropertyGetHookNoRead, []Code{GetHookNoRead}},
	{idParameterImplicitlyNullable, []Code{ImplicitlyNullableParameter}},
	{idNullCoalesceProperty, []Code{NonNullableCoalesce, ImpossibleCoalesce}},
	{idNullCoalesceInitializedProperty, []Code{NonNullableCoalesce, ImpossibleCoalesce}},
	{idIssetVariable, []Code{RedundantIsset, ImpossibleIsset}},
	{idIssetOffset, []Code{RedundantIsset, ImpossibleIsset}},
	{idIssetProperty, []Code{RedundantIsset, ImpossibleIsset}},
	{idIssetInitializedProperty, []Code{RedundantIsset, ImpossibleIsset}},
	{idIssetExpr, []Code{RedundantIsset, ImpossibleIsset}},
	{idEmptyVariable, []Code{RedundantEmpty, ImpossibleEmpty}},
	{idEmptyOffset, []Code{RedundantEmpty, ImpossibleEmpty}},
	{idEmptyProperty, []Code{RedundantEmpty, ImpossibleEmpty}},
	{idEmptyInitializedProperty, []Code{RedundantEmpty, ImpossibleEmpty}},
	{idEmptyExpr, []Code{RedundantEmpty, ImpossibleEmpty}},
	{idInstanceofInvalidExprType, []Code{InvalidInstanceOf}},
	{idVarTagVariableNotFound, []Code{UnknownVarTagVariable}},
	{idVarTagDifferentVariable, []Code{UnknownVarTagVariable}},
	{idGenericsRequiredTypeAfterOptional, []Code{RequiredTemplateAfterOptional}},
	{idPropertyPhpDocType, []Code{MismatchingDocblockPropertyType, IncompatiblePropertyType}},
	{idPropertyOnlyWritten, []Code{UnreadProperty}},
	{idPropertyUnused, []Code{UnreadProperty}},
	{idPropertyNeverRead, []Code{UnreadProperty}},
	{idPropertyOnlyRead, []Code{UnwrittenProperty}},
	{idPropertyNeverWritten, []Code{UnwrittenProperty}},
	{idGenericsNotGeneric, []Code{ExcessTypeArguments, ExcessAliasTypeArguments}},
	{idGenericsMoreTypes, []Code{ExcessTypeArguments, ExcessAliasTypeArguments}},
	{idOffsetNonArray, []Code{InvalidDestructuring}},
	{idOffsetAssignDim, []Code{InvalidOffsetWrite}},
	{idOffsetAssignValue, []Code{InvalidOffsetValue}},
	{idGenericsNotCompatible, []Code{InvalidAncestorType}},
	{idRegexpPattern, []Code{InvalidRegex}},
	{idStaticAsymmetricVisibility, []Code{StaticAsymmetricVisibility}},
	{idUnsetOffset, []Code{InvalidOffsetUnset}},
	{idForeachEmptyArray, []Code{EmptyIterator}},
	{idArrayUnpackNonIterable, []Code{InvalidArrayUnpacking}},
	{idArrayUnpackStringOffset, []Code{StringKeyUnpacking}},
	{idArgumentUnpackNonIterable, []Code{InvalidArgumentUnpacking}},
	{idArgumentUnresolvableType, []Code{UnresolvableArgument}},
	{idAssignUnused, []Code{UnusedAssignment}},
	{idAssignOverwritten, []Code{OverwrittenAssignment}},
	{idPreIncType, []Code{InvalidStepOperand}},
	{idPostIncType, []Code{InvalidStepOperand}},
	{idPreDecType, []Code{InvalidStepOperand}},
	{idPostDecType, []Code{InvalidStepOperand}},
	{idMagicOutOfClass, []Code{EmptyMagicConstant}},
	{idMagicOutOfTrait, []Code{EmptyMagicConstant}},
	{idMagicOutOfFunction, []Code{EmptyMagicConstant}},
	{idMagicOutOfNamespace, []Code{EmptyMagicConstant}},
	{idBooleanAndResultUnused, []Code{UnusedExpression}},
	{idBooleanOrResultUnused, []Code{UnusedExpression}},
	{idLogicalAndResultUnused, []Code{UnusedExpression}},
	{idLogicalOrResultUnused, []Code{UnusedExpression}},
	{idLogicalXorResultUnused, []Code{UnusedExpression}},
	{idTernaryResultUnused, []Code{UnusedExpression}},
	{idEnumConstructor, []Code{InvalidEnumMember}},
	{idEnumDestructor, []Code{InvalidEnumMember}},
	{idEnumMagicMethod, []Code{InvalidEnumMember}},
	{idEnumDebugInfoNotSupported, []Code{InvalidEnumMember}},
	{idEnumMethodRedeclaration, []Code{InvalidEnumMember}},
	{idEnumSerializable, []Code{InvalidEnumMember}},
	{idEnumDuplicateValue, []Code{DuplicateEnumValue}},
	{idClassExtendsEnum, []Code{InvalidAncestorKind}},
	{idClassExtendsInterface, []Code{InvalidAncestorKind}},
	{idClassExtendsTrait, []Code{InvalidAncestorKind}},
	{idClassImplementsClass, []Code{InvalidAncestorKind}},
	{idClassImplementsTrait, []Code{InvalidAncestorKind}},
	{idClassImplementsEnum, []Code{InvalidAncestorKind}},
	{idEnumImplementsClass, []Code{InvalidAncestorKind}},
	{idEnumImplementsTrait, []Code{InvalidAncestorKind}},
	{idEnumImplementsEnum, []Code{InvalidAncestorKind}},
	{idInterfaceExtendsClass, []Code{InvalidAncestorKind}},
	{idInterfaceExtendsTrait, []Code{InvalidAncestorKind}},
	{idInterfaceExtendsEnum, []Code{InvalidAncestorKind}},
	{idTraitUseClass, []Code{InvalidAncestorKind}},
	{idTraitUseInterface, []Code{InvalidAncestorKind}},
	{idTraitUseEnum, []Code{InvalidAncestorKind}},
	{idClassReadOnly, []Code{ReadonlyMismatch}},
	{idClassNonReadOnly, []Code{ReadonlyMismatch}},
	{idClassDuplicateMethod, []Code{DuplicateMember}},
	{idClassDuplicateProperty, []Code{DuplicateMember}},
	{idClassDuplicateConstant, []Code{DuplicateMember}},
	{idEnumDuplicateMethod, []Code{DuplicateMember}},
	{idEnumDuplicateConstant, []Code{DuplicateMember}},
	{idEnumDuplicateEnumCase, []Code{DuplicateMember}},
	{idInterfaceDuplicateMethod, []Code{DuplicateMember}},
	{idInterfaceDuplicateConstant, []Code{DuplicateMember}},
	{idInterfaceDuplicateProperty, []Code{DuplicateMember}},
	{idTraitDuplicateMethod, []Code{DuplicateMember}},
	{idTraitDuplicateProperty, []Code{DuplicateMember}},
	{idTraitDuplicateConstant, []Code{DuplicateMember}},
	{idPropertyStatic, []Code{IncompatiblePropertyOverride}},
	{idPropertyNonStatic, []Code{IncompatiblePropertyOverride}},
	{idPropertyReadOnly, []Code{IncompatiblePropertyOverride}},
	{idPropertyReadWrite, []Code{IncompatiblePropertyOverride}},
	{idPropertyNotReadable, []Code{IncompatiblePropertyOverride}},
	{idPropertyNotWritable, []Code{IncompatiblePropertyOverride}},
	{idPropertyVisibility, []Code{IncompatiblePropertyOverride}},
	{idPropertySetVisibility, []Code{IncompatiblePropertyOverride}},
	{idPropertyNativeType, []Code{IncompatiblePropertyOverride}},
	{idPropertyMissingNativeType, []Code{IncompatiblePropertyOverride}},
	{idPropertyExtraNativeType, []Code{IncompatiblePropertyOverride}},
	{idPropertyParentPropertyFinal, []Code{IncompatiblePropertyOverride}},
	{idClassConstantFinal, []Code{IncompatibleConstantOverride}},
	{idClassConstantNonFinal, []Code{IncompatibleConstantOverride}},
	{idClassConstantVisibility, []Code{IncompatibleConstantOverride}},
	{idClassConstantNativeType, []Code{IncompatibleConstantOverride}},
	{idClassConstantMissingNativeType, []Code{IncompatibleConstantOverride}},
	{idClassConstantValue, []Code{IncompatibleConstantOverride, InvalidConstantValue}},
	{idAssignPropertyReadOnly, []Code{UnwritableProperty}},
	{idPropertyWriteOnly, []Code{UnreadableProperty}},
	{idPropertySetHookNativeParameterType, []Code{InvalidSetHookParameter}},
	{idClassConstantOnTrait, []Code{TraitConstantAccess}},
	{idClassConstantNameType, []Code{InvalidConstantName}},
	{idClassDeprecatedAttribute, []Code{InvalidAttributeTarget}},
	{idEnumDeprecatedAttribute, []Code{InvalidAttributeTarget}},
	{idInterfaceDeprecatedAttribute, []Code{InvalidAttributeTarget}},
	{idTraitDeprecatedAttribute, []Code{InvalidAttributeTarget}},
	{idClassAllowDynamicPropertiesReadonly, []Code{InvalidAttributeTarget}},
	{idEnumAllowDynamicProperties, []Code{InvalidAttributeTarget}},
	{idInterfaceAllowDynamicProperties, []Code{InvalidAttributeTarget}},
	{idTraitAllowDynamicProperties, []Code{InvalidAttributeTarget}},
	{idClassConstantOverrideAttribute, []Code{InvalidAttributeTarget}},
	{idEnumCaseOverrideAttribute, []Code{InvalidAttributeTarget}},
	{idPropertyOverrideAttribute, []Code{InvalidAttributeTarget}},
	{idAttributeNonRepeatable, []Code{RepeatedAttribute}},
	{idAttributeNotAttribute, []Code{NotAnAttribute}},
	{idArgumentMissing, []Code{MissingArgument}},
	{idArgumentNamedNotSupported, []Code{StringKeyUnpacking}},
	{idArgumentDuplicate, []Code{DuplicateArgument}},
	{idArgumentNamed, []Code{DisallowedNamedArgument}},
	{idParameterRequiredAfterOptional, []Code{RequiredAfterOptional}},
	{idCastDeprecated, []Code{DeprecatedSyntax}},
	{idBacktickDeprecated, []Code{DeprecatedSyntax}},
	{idFinallyDeprecatedReturn, []Code{DeprecatedSyntax}},
	{idFinallyExitPoint, []Code{OverwrittenReturn}},
	{idClassSerializable, []Code{MissingMagicSerialization}},
	{idMethodTentativeReturnType, []Code{IncompatibleTentativeReturn}},
	{idMethodFinalPrivate, []Code{FinalPrivateMethod}},
	{idArgumentUnused, []Code{IgnoredArgument}},
	{idCloneNonObject, []Code{InvalidClone}},
	{idPipeByRef, []Code{PipedReference}},
	{idParameterUnresolvableNativeType, []Code{UnresolvableNativeType}},
	{idAttributeNotFound, []Code{NonExistentClass}},
	{idAttributeNoConstructor, []Code{TooManyArguments}},
	{idAttributeConstructorNotPublic, []Code{InaccessibleMethod}},
	{idPropertyOverride, []Code{InvalidOverrideAttribute}},
	{idClassConstantOverride, []Code{InvalidOverrideAttribute}},
	{idEnumCaseOverride, []Code{InvalidOverrideAttribute}},
	{idPropertyAssignByRef, []Code{InaccessibleProperty}},
	{idReturnUnresolvableNativeType, []Code{UnresolvableNativeType}},
	{idPropertyUnresolvableNativeType, []Code{UnresolvableNativeType}},
	{idAssignUnusedFlow, []Code{UnusedAssignmentFlow}},
	{idVariableUnused, []Code{UnreadVariable}},
	{idAssignRedundant, []Code{RedundantAssignment}},
	{idPreIncUnused, []Code{UnusedStep}},
	{idPostIncUnused, []Code{UnusedStep}},
	{idPreDecUnused, []Code{UnusedStep}},
	{idPostDecUnused, []Code{UnusedStep}},
	{idPreIncOverwritten, []Code{OverwrittenStep}},
	{idPostIncOverwritten, []Code{OverwrittenStep}},
	{idPreDecOverwritten, []Code{OverwrittenStep}},
	{idPostDecOverwritten, []Code{OverwrittenStep}},
	{idPreIncUnusedFlow, []Code{UnusedStepFlow}},
	{idPostIncUnusedFlow, []Code{UnusedStepFlow}},
	{idPreDecUnusedFlow, []Code{UnusedStepFlow}},
	{idPostDecUnusedFlow, []Code{UnusedStepFlow}},
	{idForeachUnusedValue, []Code{UnusedForeachValue}},
	{idForeachValueOverwritten, []Code{OverwrittenForeachValue}},
	{idForeachUnusedValueFlow, []Code{UnusedForeachValueFlow}},
	{idForeachUnusedKey, []Code{UnusedForeachKey}},
	{idForeachKeyOverwritten, []Code{OverwrittenForeachKey}},
	{idForeachUnusedKeyFlow, []Code{UnusedForeachKeyFlow}},
	{idCatchUnusedVariableFlow, []Code{UnusedCaughtFlow}},
	{idArrayUnusedOffset, []Code{UnusedArrayItem}},
	{idArrayOffsetOverwritten, []Code{OverwrittenArrayItem}},
	{idArrayUnusedOffsetFlow, []Code{UnusedArrayItemFlow}},
	{idForeachValueOverwrite, []Code{ForeachValueOverwrite}},
	{idForeachKeyOverwrite, []Code{ForeachKeyOverwrite}},
	{idForVariableOverwrite, []Code{ForOverwrite}},
	{idParameterMissing, []Code{IncompatibleOverride}},
	{idParameterByRef, []Code{IncompatibleOverride}},
	{idParameterNotByRef, []Code{IncompatibleOverride}},
	{idParameterNotOptional, []Code{IncompatibleOverride}},
	{idParameterNotVariadic, []Code{IncompatibleOverride}},
	{idParameterVariadic, []Code{IncompatibleOverride}},
	{idMethodStatic, []Code{IncompatibleOverride}},
	{idMethodNonStatic, []Code{IncompatibleOverride}},
	{idMethodAbstractOverridingNonAbstract, []Code{IncompatibleOverride}},
	{idMethodReturnByRef, []Code{IncompatibleOverride}},
	{idMethodVisibility, []Code{LessVisibleOverride}},
}

var identifierCodes = func() map[string]codeSet {
	m := make(map[string]codeSet, len(phpstanIdentifiers))
	for _, id := range phpstanIdentifiers {
		m[id.name] = m[id.name].union(codes(id.codes...))
	}
	return m
}()

func addIdentifier(id identifier) {
	phpstanIdentifiers = append(phpstanIdentifiers, id)
	identifierCodes[id.name] = identifierCodes[id.name].union(codes(id.codes...))
}

func PHPStanIdentifiers() iter.Seq2[string, []Code] { return identifiers(phpstanIdentifiers) }

func identifiers(list []identifier) iter.Seq2[string, []Code] {
	return func(yield func(string, []Code) bool) {
		for _, id := range list {
			if !yield(id.name, id.codes) {
				return
			}
		}
	}
}

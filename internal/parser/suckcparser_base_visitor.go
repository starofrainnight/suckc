// Code generated from SuckCParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // SuckCParser

import "github.com/antlr4-go/antlr/v4"

type BaseSuckCParserVisitor struct {
	*antlr.BaseParseTreeVisitor
}

func (v *BaseSuckCParserVisitor) VisitTranslationUnit(ctx *TranslationUnitContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitPrimaryExpression(ctx *PrimaryExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitIdExpression(ctx *IdExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitUnqualifiedId(ctx *UnqualifiedIdContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitQualifiedId(ctx *QualifiedIdContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitNestedNameSpecifier(ctx *NestedNameSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitPostfixExpression(ctx *PostfixExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitExpressionList(ctx *ExpressionListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitUnaryExpression(ctx *UnaryExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitUnaryOperator(ctx *UnaryOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitNoExceptExpression(ctx *NoExceptExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCastExpression(ctx *CastExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitPointerMemberExpression(ctx *PointerMemberExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitMultiplicativeExpression(ctx *MultiplicativeExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitAdditiveExpression(ctx *AdditiveExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitShiftExpression(ctx *ShiftExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitShiftOperator(ctx *ShiftOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitRelationalExpression(ctx *RelationalExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitEqualityExpression(ctx *EqualityExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitAndExpression(ctx *AndExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitExclusiveOrExpression(ctx *ExclusiveOrExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitInclusiveOrExpression(ctx *InclusiveOrExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitLogicalAndExpression(ctx *LogicalAndExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitLogicalOrExpression(ctx *LogicalOrExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitConditionalExpression(ctx *ConditionalExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitAssignmentExpression(ctx *AssignmentExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitAssignmentOperator(ctx *AssignmentOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitExpression(ctx *ExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitConstantExpression(ctx *ConstantExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitStatement(ctx *StatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitLabeledStatement(ctx *LabeledStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitExpressionStatement(ctx *ExpressionStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCompoundStatement(ctx *CompoundStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitStatementSeq(ctx *StatementSeqContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitSelectionStatement(ctx *SelectionStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCondition(ctx *ConditionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitIterationStatement(ctx *IterationStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitForInitStatement(ctx *ForInitStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitForRangeDeclaration(ctx *ForRangeDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitForRangeInitializer(ctx *ForRangeInitializerContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitJumpStatement(ctx *JumpStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitDeclarationStatement(ctx *DeclarationStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitDeclarationSeq(ctx *DeclarationSeqContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitDeclaration(ctx *DeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCImportRegion(ctx *CImportRegionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCDeclarationSeq(ctx *CCDeclarationSeqContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCExternalDeclaration(ctx *CCExternalDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCAttributesOpt(ctx *CCAttributesOptContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCAttribute(ctx *CCAttributeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCAttributeName(ctx *CCAttributeNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCParenGroup(ctx *CCParenGroupContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCDeclSpecifiers(ctx *CCDeclSpecifiersContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCDeclSpecifierPart(ctx *CCDeclSpecifierPartContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCQualifier(ctx *CCQualifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCTypedefName(ctx *CCTypedefNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCBuiltinTypeSpecifier(ctx *CCBuiltinTypeSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCStructOrUnionSpecifier(ctx *CCStructOrUnionSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCMemberDeclaration(ctx *CCMemberDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCMemberDeclaratorList(ctx *CCMemberDeclaratorListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCMemberDeclarator(ctx *CCMemberDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCBitField(ctx *CCBitFieldContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCEnumSpecifier(ctx *CCEnumSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCEnumeratorList(ctx *CCEnumeratorListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCEnumerator(ctx *CCEnumeratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCTypeofSpecifier(ctx *CCTypeofSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCTypeName(ctx *CCTypeNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCIdentifier(ctx *CCIdentifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCDeclarator(ctx *CCDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCPlainDeclarator(ctx *CCPlainDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCPointerOperator(ctx *CCPointerOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCPointerQualifier(ctx *CCPointerQualifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCDirectDeclarator(ctx *CCDirectDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCPlainDirectDeclarator(ctx *CCPlainDirectDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCDirectDeclaratorSuffix(ctx *CCDirectDeclaratorSuffixContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCPlainDirectDeclaratorSuffix(ctx *CCPlainDirectDeclaratorSuffixContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCAbstractDeclarator(ctx *CCAbstractDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCAbstractDirectDeclarator(ctx *CCAbstractDirectDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCAbstractDirectDeclaratorSuffix(ctx *CCAbstractDirectDeclaratorSuffixContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCArraySuffix(ctx *CCArraySuffixContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCFunctionSuffix(ctx *CCFunctionSuffixContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCParameterTypeList(ctx *CCParameterTypeListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCParameterDeclaration(ctx *CCParameterDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCInitDeclaratorList(ctx *CCInitDeclaratorListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCInitDeclarator(ctx *CCInitDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCInitializerClause(ctx *CCInitializerClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCBracedInitList(ctx *CCBracedInitListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCCompoundStatement(ctx *CCCompoundStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCBlockItem(ctx *CCBlockItemContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCLinkageSpecification(ctx *CCLinkageSpecificationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCStatement(ctx *CCStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCExpression(ctx *CCExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCAssignmentExpression(ctx *CCAssignmentExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCAssignmentOperator(ctx *CCAssignmentOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCConditionalExpression(ctx *CCConditionalExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCLogicalOrExpression(ctx *CCLogicalOrExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCLogicalAndExpression(ctx *CCLogicalAndExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCInclusiveOrExpression(ctx *CCInclusiveOrExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCExclusiveOrExpression(ctx *CCExclusiveOrExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCAndExpression(ctx *CCAndExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCEqualityExpression(ctx *CCEqualityExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCRelationalExpression(ctx *CCRelationalExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCAdditiveExpression(ctx *CCAdditiveExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCMultiplicativeExpression(ctx *CCMultiplicativeExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCUnaryExpression(ctx *CCUnaryExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCUnaryOperator(ctx *CCUnaryOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCPostfixExpression(ctx *CCPostfixExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCPostfixSuffix(ctx *CCPostfixSuffixContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCArgumentExpressionList(ctx *CCArgumentExpressionListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCPrimaryExpression(ctx *CCPrimaryExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCCConstantExpression(ctx *CCConstantExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitBlockDeclaration(ctx *BlockDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitFunctionPointerDeclarator(ctx *FunctionPointerDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitSimpleTypedefDeclarator(ctx *SimpleTypedefDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitTypedefDeclaration(ctx *TypedefDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitSimpleDeclaration(ctx *SimpleDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitEmptyDeclaration_(ctx *EmptyDeclaration_Context) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitDeclSpecifier(ctx *DeclSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitDeclSpecifierSeq(ctx *DeclSpecifierSeqContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitStorageClassSpecifier(ctx *StorageClassSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitFunctionSpecifier(ctx *FunctionSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitTypedefName(ctx *TypedefNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitTypeSpecifier(ctx *TypeSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitTrailingTypeSpecifier(ctx *TrailingTypeSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitTypeSpecifierSeq(ctx *TypeSpecifierSeqContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitTrailingTypeSpecifierSeq(ctx *TrailingTypeSpecifierSeqContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitSimpleTypeSpecifier(ctx *SimpleTypeSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitTypeName(ctx *TypeNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitDecltypeSpecifier(ctx *DecltypeSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitElaboratedTypeSpecifier(ctx *ElaboratedTypeSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitEnumName(ctx *EnumNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitEnumSpecifier(ctx *EnumSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitEnumHead(ctx *EnumHeadContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitEnumkey(ctx *EnumkeyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitEnumbase(ctx *EnumbaseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitEnumeratorList(ctx *EnumeratorListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitEnumeratorDefinition(ctx *EnumeratorDefinitionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitEnumerator(ctx *EnumeratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitAsmDefinition(ctx *AsmDefinitionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitLinkageSpecification(ctx *LinkageSpecificationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitAliasDeclaration(ctx *AliasDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitStaticAssertDeclaration(ctx *StaticAssertDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitUsingDeclaration(ctx *UsingDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitUsingDirective(ctx *UsingDirectiveContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitNamespaceName(ctx *NamespaceNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitOriginalNamespaceName(ctx *OriginalNamespaceNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitNamespaceAlias(ctx *NamespaceAliasContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitAttributeSpecifierSeq(ctx *AttributeSpecifierSeqContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitAttributeSpecifier(ctx *AttributeSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitAlignmentSpecifier(ctx *AlignmentSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitAttributeList(ctx *AttributeListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitAttribute(ctx *AttributeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitAttributeNamespace(ctx *AttributeNamespaceContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitAttributeArgumentClause(ctx *AttributeArgumentClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitBalancedTokenSeq(ctx *BalancedTokenSeqContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitBalancedToken(ctx *BalancedTokenContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitInitDeclarator(ctx *InitDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitDeclarator(ctx *DeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitPointerDeclarator(ctx *PointerDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitNoPointerDeclarator(ctx *NoPointerDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitParametersAndQualifiers(ctx *ParametersAndQualifiersContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitTrailingReturnType(ctx *TrailingReturnTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitPointerOperator(ctx *PointerOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCvQualifierSeq(ctx *CvQualifierSeqContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCvQualifier(ctx *CvQualifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitDeclaratorid(ctx *DeclaratoridContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitTypeId(ctx *TypeIdContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitAbstractDeclarator(ctx *AbstractDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitPointerAbstractDeclarator(ctx *PointerAbstractDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitNoPointerAbstractDeclarator(ctx *NoPointerAbstractDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitParameterDeclarationClause(ctx *ParameterDeclarationClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitParameterDeclarationList(ctx *ParameterDeclarationListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitParameterDeclaration(ctx *ParameterDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitFunctionDefinition(ctx *FunctionDefinitionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitFunctionDeclarator(ctx *FunctionDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitFunctionBody(ctx *FunctionBodyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitInitializer(ctx *InitializerContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitBraceOrEqualInitializer(ctx *BraceOrEqualInitializerContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitInitializerClause(ctx *InitializerClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitInitializerList(ctx *InitializerListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitBracedInitList(ctx *BracedInitListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitClassName(ctx *ClassNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitClassSpecifier(ctx *ClassSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitClassHead(ctx *ClassHeadContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitClassHeadName(ctx *ClassHeadNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitClassVirtSpecifier(ctx *ClassVirtSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitMemberSpecification(ctx *MemberSpecificationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitMemberDeclaration(ctx *MemberDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitMemberDeclaratorList(ctx *MemberDeclaratorListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitMemberDeclarator(ctx *MemberDeclaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitVirtualSpecifierSeq(ctx *VirtualSpecifierSeqContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitVirtualSpecifier(ctx *VirtualSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitBaseClause(ctx *BaseClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitBaseSpecifierList(ctx *BaseSpecifierListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitBaseSpecifier(ctx *BaseSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitClassOrDeclType(ctx *ClassOrDeclTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitBaseTypeSpecifier(ctx *BaseTypeSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitAccessSpecifier(ctx *AccessSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitTypeNameSpecifier(ctx *TypeNameSpecifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitDecimalLiteral(ctx *DecimalLiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitOctalLiteral(ctx *OctalLiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitHexadecimalLiteral(ctx *HexadecimalLiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitBinaryLiteral(ctx *BinaryLiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitIntegerLiteral(ctx *IntegerLiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitCharacterLiteral(ctx *CharacterLiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitStringLiteral(ctx *StringLiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitFloatingLiteral(ctx *FloatingLiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitBooleanLiteral(ctx *BooleanLiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitPointerLiteral(ctx *PointerLiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseSuckCParserVisitor) VisitLiteral(ctx *LiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

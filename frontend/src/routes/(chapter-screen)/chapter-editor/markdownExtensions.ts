import {Tag, tags} from "@lezer/highlight"
import {type MarkdownConfig} from "@lezer/markdown"

// copied from lezer
let Punctuation = /[!"#$%&'()*+,\-.\/:;<=>?@\[\\\]^_`{|}~\xA1\u2010-\u2027]/
try {
	Punctuation = new RegExp("[\\p{S}|\\p{P}]", "u")
} catch (_) {}

const UnderlineDelimiter = {resolve: "Underline", mark: "UnderlineMark"}

export const underlineTag = Tag.define()

// adapted from lezer strikethrough
export const Underline: MarkdownConfig = {
	defineNodes: [
		{
			name: "Underline",
			style: underlineTag,
		},
		{
			name: "UnderlineMark",
			style: tags.processingInstruction,
		},
	],
	parseInline: [
		{
			name: "Underline",
			parse(cx, next, pos) {
				// 95 is '_' in ascii
				if (next != 95 || cx.char(pos + 1) != 95 || cx.char(pos + 2) == 95) return -1
				let before = cx.slice(pos - 1, pos),
					after = cx.slice(pos + 2, pos + 3)
				let sBefore = /\s|^$/.test(before),
					sAfter = /\s|^$/.test(after)
				let pBefore = Punctuation.test(before),
					pAfter = Punctuation.test(after)
				return cx.addDelimiter(
					UnderlineDelimiter,
					pos,
					pos + 2,
					!sAfter && (!pAfter || sBefore || pBefore),
					!sBefore && (!pBefore || sAfter || pAfter),
				)
			},
			before: "Emphasis", // prevent override from **TEXT**
		},
	],
}

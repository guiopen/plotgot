import {tags} from "@lezer/highlight"
import {HighlightStyle} from "@codemirror/language"
import {commonmarkLanguage, markdown} from "@codemirror/lang-markdown"
import {Strikethrough} from "@lezer/markdown"

export const plotgotMarkdown = markdown({
	base: commonmarkLanguage,
	extensions: [
		Strikethrough,
		{
			remove: [
				"IndentedCode",
				"FencedCode",
				"InlineCode",
				"HardBreak",
				"HTMLBlock",
				"HTMLTag",
				"Entity",
				"Link",
				"LinkReference",
				"SetextHeading",
			],
		},
	],
	addKeymap: false,
	completeHTMLTags: false,
	pasteURLAsLink: false,
})

const markdownHighlightStyle = HighlightStyle.define([
	{
		// # TEXT HERE
		tag: tags.heading1,
		fontWeight: "bold",
		fontSize: "2.2em",
	},
	{
		// ## TEXT HERE
		tag: tags.heading2,
		fontWeight: "bold",
		fontSize: "2.0em",
	},
	{
		// ### TEXT HERE
		tag: tags.heading3,
		fontWeight: "bold",
		fontSize: "1.8em",
	},
	{
		// #### TEXT HERE
		tag: tags.heading4,
		fontWeight: "bold",
		fontSize: "1.6em",
	},
	{
		// ##### TEXT HERE
		tag: tags.heading5,
		fontWeight: "bold",
		fontSize: "1.4em",
	},
	{
		// ###### TEXT HERE
		tag: tags.heading6,
		fontWeight: "bold",
		fontSize: "1.2em",
	},
	{
		// **TEXT HERE**
		tag: tags.strong,
		fontWeight: "bold",
	},
	{
		// *TEXT HERE*
		tag: tags.emphasis,
		fontStyle: "italic",
	},
	{
		// ~~TEXT HERE~~
		tag: tags.strikethrough,
		textDecoration: "line-through",
	},
	{
		// > TEXT HERE
		tag: tags.quote,
		// TODO: maybe we could use the "casual" feature from the font
	},
	{
		// - TEXT HERE
    tag: tags.list,
		// TODO
	},
	{
		// ![TEXT HERE](url)
		tag: tags.link,
		// TODO
	},
	{
		// ![alt](URL HERE)
		tag: tags.url,
		// TODO
	},
	{
		// ![alt](url "TEXT HERE")
		tag: tags.string,
		// TODO
	},
	{
		// --- or ***
		tag: tags.contentSeparator,
		fontSize: "1.2em",
		fontWeight: "bold",
		letterSpacing: "0.4em",
		opacity: "0.5",
	},
	{
		// markdown features like *_*, **_** or # _
		tag: tags.processingInstruction,
		opacity: "0.5",
	},
])

export default markdownHighlightStyle

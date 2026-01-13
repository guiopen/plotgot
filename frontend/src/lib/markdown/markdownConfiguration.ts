import {tags} from "@lezer/highlight"
import {HighlightStyle} from "@codemirror/language"
import {commonmarkLanguage, markdown} from "@codemirror/lang-markdown"
import {Strikethrough} from "@lezer/markdown"
import {Underline, underlineTag} from "./markdownExtensions"

export const plotgotMarkdown = markdown({
	base: commonmarkLanguage,
	extensions: [
		Strikethrough,
		Underline,
		{
			remove: [
				"IndentedCode",
				"FencedCode",
				"InlineCode",
				"HardBreak",
				"HTMLBlock",
				"HTMLTag",
				"BulletList",
				"OrderedList",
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

export const highlightStyle = HighlightStyle.define([
	{
		// # TEXT
		tag: tags.heading1,
		fontWeight: "bold",
		fontSize: "2.2em",
	},
	{
		// ## TEXT
		tag: tags.heading2,
		fontWeight: "bold",
		fontSize: "2.0em",
	},
	{
		// ### TEXT
		tag: tags.heading3,
		fontWeight: "bold",
		fontSize: "1.8em",
	},
	{
		// #### TEXT
		tag: tags.heading4,
		fontWeight: "bold",
		fontSize: "1.6em",
	},
	{
		// ##### TEXT
		tag: tags.heading5,
		fontWeight: "bold",
		fontSize: "1.4em",
	},
	{
		// ###### TEXT
		tag: tags.heading6,
		fontWeight: "bold",
		fontSize: "1.2em",
	},
	{
		// **TEXT**
		tag: tags.strong,
		fontWeight: "bold",
	},
	{
		// *TEXT*
		tag: tags.emphasis,
		fontStyle: "italic",
		// TODO: italic doesn't work with recursive font
	},
	{
		// ~~TEXT~~
		tag: tags.strikethrough,
		textDecoration: "line-through",
	},
	{
		// __TEXT__
		tag: underlineTag,
		textDecoration: "underline",
	},
	{
		// > TEXT
		tag: tags.quote,
		// TODO: maybe we could use the "casual" feature from the font
	},
	{
		// ![TEXT](url)
		tag: tags.link,
		// TODO
	},
	{
		// ![alt](TEXT)
		tag: tags.url,
		// TODO
	},
	{
		// ![alt](url "TEXT")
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
		// marks like *TEXT*, **TEXT** or # TEXT
		tag: tags.processingInstruction,
		opacity: "0.5",
	},
])

package mtpfs

import (
	"AndroidTransfer/internal/mtp"

	lib "github.com/ganeshrvel/go-mtpfs/mtp"
)

func getFormat(f uint16) mtp.Format {
	switch f {
	case lib.OFC_Association:
		return mtp.FormatFolder
	case lib.OFC_EXIF_JPEG,
		lib.OFC_TIFF_EP,
		lib.OFC_FlashPix,
		lib.OFC_BMP,
		lib.OFC_CIFF,
		lib.OFC_GIF,
		lib.OFC_JFIF,
		lib.OFC_PCD,
		lib.OFC_PICT,
		lib.OFC_PNG,
		lib.OFC_TIFF,
		lib.OFC_TIFF_IT,
		lib.OFC_JP2,
		lib.OFC_JPX,
		lib.OFC_DNG,
		lib.OFC_CANON_CRW,
		lib.OFC_CANON_CRW3,
		lib.OFC_CANON_CHDK_CRW,
		lib.OFC_MTP_WindowsImageFormat:
		return mtp.FormatImage
	case lib.OFC_AIFF,
		lib.OFC_WAV,
		lib.OFC_MP3,
		lib.OFC_MTP_M4A,
		lib.OFC_MTP_UndefinedAudio,
		lib.OFC_MTP_WMA,
		lib.OFC_MTP_OGG,
		lib.OFC_MTP_AAC,
		lib.OFC_MTP_AudibleCodec,
		lib.OFC_MTP_FLAC:
		return mtp.FormatAudio
	case lib.OFC_AVI,
		lib.OFC_MPEG,
		lib.OFC_ASF,
		lib.OFC_CANON_MOV,
		lib.OFC_MTP_UndefinedVideo,
		lib.OFC_MTP_WMV,
		lib.OFC_MTP_MP4,
		lib.OFC_MTP_MP2,
		lib.OFC_MTP_3GP:
		return mtp.FormatVideo
	case lib.OFC_Script,
		lib.OFC_Text,
		lib.OFC_HTML,
		lib.OFC_DPOF,
		lib.OFC_MTP_UndefinedDocument,
		lib.OFC_MTP_AbstractDocument,
		lib.OFC_MTP_XMLDocument,
		lib.OFC_MTP_MSWordDocument,
		lib.OFC_MTP_MHTCompiledHTMLDocument,
		lib.OFC_MTP_MSExcelSpreadsheetXLS,
		lib.OFC_MTP_MSPowerpointPresentationPPT,
		lib.OFC_MTP_vCard2,
		lib.OFC_MTP_vCard3,
		lib.OFC_MTP_vCalendar1,
		lib.OFC_MTP_vCalendar2:
		return mtp.FormatText
	default:
		return mtp.FormatUnknown
	}
}

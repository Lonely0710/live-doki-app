// Read local bytes only. No announcement text is evaluated as code.
ObjC.import('AppKit')
ObjC.import('Vision')
ObjC.import('PDFKit')

function run(argv) {
    const data = $.NSFileHandle.fileHandleWithStandardInput.readDataToEndOfFile
    const pdf = argv[0] === 'png' ? null : $.PDFDocument.alloc.initWithData(data)
    if (pdf && (pdf.isNil() || pdf.pageCount < 1 || pdf.pageCount > 3)) throw Error('PDF')
    const pages = []
    for (let i = 0; i < (pdf ? pdf.pageCount : 1); i++) {
        const img = pdf ? pdf.pageAtIndex(i).thumbnailOfSizeForBox($.NSMakeSize(2800,3200),0) : $.NSImage.alloc.initWithData(data)
        const handler = $.VNImageRequestHandler.alloc.initWithDataOptions(img.TIFFRepresentation,$({}))
        const rows = []
        function read(x,y,w,h) {
            const req = $.VNRecognizeTextRequest.alloc.init
            req.recognitionLanguages = $(['ja-JP','en-US'])
            req.usesLanguageCorrection = false
            req.regionOfInterest = $.CGRectMake(x,y,w,h)
            const err = Ref()
            if (!handler.performRequestsError($.NSArray.arrayWithObject(req),err)) throw Error(ObjC.unwrap(err[0].localizedDescription))
            const results = req.results
            for (let j = 0; j < results.count; j++) {
                const o = results.objectAtIndex(j)
                const b = o.boundingBox
                const s = ObjC.unwrap(o.topCandidates(1).firstObject.string)
                rows.push({Text:s, X:x+w*(b.origin.x+b.size.width/2), Y:1-y-h*(b.origin.y+b.size.height/2)})
            }
        }
        read(0,0,1,1)
        // The narrow outer column has very small white-on-black time labels.
        if (argv[0] === 'rsr') read(0.715,0.32,0.19,0.5)
        pages.push(rows)
    }
    return JSON.stringify(pages)
}

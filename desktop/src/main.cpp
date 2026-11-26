#include "backend.h"

#include <QColor>
#include <QCommandLineParser>
#include <QDir>
#include <QFile>
#include <QFileInfo>
#include <QFileSystemWatcher>
#include <QFontDatabase>
#include <QGuiApplication>
#include <QStyleHints>
#include <QImage>
#include <QQmlApplicationEngine>
#include <QQmlContext>
#include <QQuickStyle>
#include <QQuickWindow>
#include <QRegularExpression>
#include <QTextStream>
#include <cmath>

namespace {
class DeskTheme final : public QObject {
    Q_OBJECT
    Q_PROPERTY(QColor accent READ accent NOTIFY changed)
    Q_PROPERTY(bool dark READ dark NOTIFY changed)

public:
    DeskTheme()
    {
        connect(&m_watcher, &QFileSystemWatcher::fileChanged, this, &DeskTheme::reload);
        connect(&m_watcher, &QFileSystemWatcher::directoryChanged, this, &DeskTheme::reload);
        connect(QGuiApplication::styleHints(), &QStyleHints::colorSchemeChanged, this, &DeskTheme::reload);
        reload();
    }
    QColor accent() const { return m_accent; }
    bool dark() const { return m_dark; }

signals:
    void changed();

private:
    static double lightness(const QColor &color)
    {
        const auto linear = [](double c) { return c <= 0.04045 ? c / 12.92 : std::pow((c + 0.055) / 1.055, 2.4); };
        return 0.2126 * linear(color.redF()) + 0.7152 * linear(color.greenF()) + 0.0722 * linear(color.blueF());
    }
    static QColor captured(const QString &text, const char *key)
    {
        const QRegularExpression line(QStringLiteral("^\\s*%1\\s*=\\s*[\"'](#[0-9a-fA-F]{6})[\"']").arg(QLatin1String(key)),
                                      QRegularExpression::MultilineOption);
        const auto match = line.match(text);
        return match.hasMatch() ? QColor(match.captured(1)) : QColor();
    }

    void reload()
    {
        const QString state = QDir::homePath() + "/.local/state";
        const QString current = state + "/omarchy/current";
        const QString file = current + "/theme/colors.toml";
        const QStringList paths{state, state + "/omarchy", current, current + "/theme", file};
        for (const auto &path : paths) {
            const QFileInfo info(path);
            const auto watched = info.isDir() ? m_watcher.directories() : m_watcher.files();
            if (info.exists() && !watched.contains(path))
                m_watcher.addPath(path);
        }

        // TIDECONTACTS_THEME=light|dark wins; then the Omarchy theme background; then the toolkit scheme.
        QColor accent, background;
        QFile config(file);
        if (config.open(QIODevice::ReadOnly)) {
            const auto text = QString::fromUtf8(config.read(65536));
            accent = captured(text, "accent");
            background = captured(text, "background");
        }
        const auto forced = qEnvironmentVariable("TIDECONTACTS_THEME");
        bool dark = QGuiApplication::styleHints()->colorScheme() == Qt::ColorScheme::Dark;
        if (background.isValid())
            dark = lightness(background) < 0.18;
        if (forced == QLatin1String("light") || forced == QLatin1String("dark"))
            dark = forced == QLatin1String("dark");

        QColor next = accent.isValid() ? accent : QColor(dark ? "#6fbf9f" : "#31624e");
        // Text and focus must stay legible (4.5:1) on the lightest or darkest surface of the chosen scheme.
        if (dark) {
            const double target = (lightness(QColor("#22302a")) + 0.05) * 4.5 - 0.05;
            for (int i = 0; i < 40 && lightness(next) < target; ++i)
                next = QColor::fromRgbF(std::min(1.0, next.redF() * 1.1 + 0.02), std::min(1.0, next.greenF() * 1.1 + 0.02), std::min(1.0, next.blueF() * 1.1 + 0.02));
        } else {
            const double target = (lightness(QColor("#e8ede1")) + 0.05) / 4.5 - 0.05;
            while (lightness(next) > target)
                next = QColor::fromRgbF(next.redF() * 0.85, next.greenF() * 0.85, next.blueF() * 0.85);
        }
        if (next != m_accent || dark != m_dark) {
            m_accent = next;
            m_dark = dark;
            emit changed();
        }
    }

    QColor m_accent;
    bool m_dark = false;
    QFileSystemWatcher m_watcher;
};
}

int main(int argc, char **argv)
{
    QGuiApplication app(argc, argv);
    app.setApplicationName("tidecontacts-desktop");
    app.setApplicationDisplayName("TideContacts");
    app.setDesktopFileName("tidecontacts-desktop");
    QQuickStyle::setStyle("Material");

    QCommandLineParser args;
    args.setApplicationDescription("Native TideContacts Community workspace.");
    args.addHelpOption();
    const QCommandLineOption profile("profile", "Open the demo or local profile.", "demo|local", "demo");
    const QCommandLineOption server("server", "Absolute path to tidecontacts-web (default: beside this application).", "path");
    const QCommandLineOption capture("capture", "Save the live demo workspace as a PNG and exit.", "png");
    args.addOptions({profile, server, capture});
    args.process(app);

    const auto profileName = args.value(profile);
    const bool demo = profileName == "demo";
    if (!args.positionalArguments().isEmpty() || (!demo && profileName != "local") || (args.isSet(capture) && !demo)) {
        QTextStream(stderr) << "Use --profile demo or --profile local; --capture is available only with demo.\n";
        return 2;
    }
    const auto program = args.isSet(server) ? args.value(server) : QCoreApplication::applicationDirPath() + "/tidecontacts-web";
    const QFileInfo executable(program);
    if (!executable.isAbsolute() || !executable.isFile() || !executable.isExecutable()) {
        QTextStream(stderr) << "No executable sidecar. Pass --server /absolute/path/to/tidecontacts-web.\n";
        return 2;
    }

    Backend backend(demo);
    DeskTheme theme;
    qmlRegisterSingletonType(QUrl("qrc:/Ink.qml"), "Tide", 1, 0, "Ink");
    QQmlApplicationEngine engine;
    engine.rootContext()->setContextProperty("backend", &backend);
    engine.rootContext()->setContextProperty("deskTheme", &theme);
    engine.rootContext()->setContextProperty("fixedFace", QFontDatabase::systemFont(QFontDatabase::FixedFont).family());
    engine.load(QUrl("qrc:/Main.qml"));
    auto *window = qobject_cast<QQuickWindow *>(engine.rootObjects().value(0));
    if (!window)
        return 1;

    if (args.isSet(capture)) {
        auto *timer = new QTimer(window);
        timer->setInterval(40);
        QObject::connect(timer, &QTimer::timeout, window, [window, timer, &backend, &app, path = args.value(capture)] {
            if (!backend.sessionError().isEmpty() || !backend.indexError().isEmpty() || !backend.detailError().isEmpty()) {
                QTextStream(stderr) << "Capture failed: the live demo records could not be loaded.\n";
                timer->stop();
                app.exit(1);
            } else if (backend.captureReady() && window->isExposed() && window->property("sceneHasRecord").toBool()) {
                const auto image = window->grabWindow();
                timer->stop();
                if (image.isNull() || !image.save(path, "PNG")) {
                    QTextStream(stderr) << "Could not save the workspace PNG.\n";
                    app.exit(1);
                } else {
                    app.exit(0);
                }
            }
        });
        QTimer::singleShot(15000, window, [&app] {
            QTextStream(stderr) << "Timed out waiting for a rendered live demo record.\n";
            app.exit(1);
        });
        timer->start();
    }
    backend.start(program);
    return app.exec();
}

#include "main.moc"

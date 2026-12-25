import Mproof.QBnet

-- 1. Постоянство трафика (Constant Rate)
#print axioms QBnet.constantTrafficVolume

-- 2. Анонимность отправителя на уровне одного узла
#print axioms QBnet.trafficIndistinguishableFromNoise

-- 3. Адаптивная анонимность и ненаблюдаемость переполнения очереди
#print axioms QBnet.adaptiveTrafficIndistinguishable

-- 4. Глобальная ненаблюдаемость сетевого трафика
#print axioms QBnet.networkTrafficIndistinguishable

-- 5. Анонимность получателя (Receiver Anonymity)
#print axioms QBnet.receiverAnonymity

-- 6a. Адаптивная ненаблюдаемость сети (событийно-зависимый планировщик)
#print axioms QBnet.adaptiveNetworkUnobservable

-- 6b. Несвязываемость адаптивных запросов и ответов (Request-Response Unlinkability)
#print axioms QBnet.adaptiveRequestResponseUnlinkable

-- 7. Устойчивость анонимности получателя к компрометации узлов (Insider Adversary)
#print axioms QBnet.insiderReceiverAnonymity

-- 8. Завершаемость flooding-рассылки за N шагов
#print axioms QBnet.floodingTerminates

-- 9. Достижимость любого пути при flooding-рассылке
#print axioms QBnet.floodingReachesPath

-- 10a. Гарантированная доставка и расшифровка сообщения
#print axioms QBnet.guaranteedDelivery

-- 10b. Гарантия приёма пакета при отсутствии переполнения очереди
#print axioms QBnet.boundedQueueAdmission

-- 11. Однотактовая ненаблюдаемость при ретрансляции с дедупликацией (seen)
#print axioms QBnet.dedupRelayTickUnobservable

-- 12a. Многотактовая глобальная ненаблюдаемость при flooding-ретрансляции
#print axioms QBnet.globalFloodingIndistinguishable

-- 12b. Многотактовая анонимность получателя при flooding-ретрансляции
#print axioms QBnet.globalFloodingReceiverAnonymity

-- 13. Ненаблюдаемость при активном MITM-противнике (задержки, дропы, инъекции)
#print axioms QBnet.activeAdversaryUnobservable

-- 14. Устойчивость к timing-атакам и сетевому/системному джиттеру
#print axioms QBnet.timedNetworkUnobservable

-- 15. Неистощаемость пула шума (fRandPool) при достаточном бюджете PoW
#print axioms QBnet.timedNodeIndistinguishableWhenProvisioned

-- 16a. Инвариантность анонимности при переполнении буферов адаптеров
#print axioms QBnet.lossyNetworkPreservesValidEnv

-- 16b. Условная доставка вдоль ненагруженных путей при потерях в адаптерах
#print axioms QBnet.conditionalDeliveryUncongested

-- 17a. Неотличимость метаданных транспортного уровня (WireFrame / hla-http)
#print axioms QBnet.transportFrameIndistinguishable

-- 17b. Сохранение валидности Proof-of-Work при транспортной упаковке
#print axioms QBnet.transportFramePreservesPoW

-- 18a. Ненаблюдаемость при комбинированном MITM, PoW-инъекциях и переполнении буферов
#print axioms QBnet.combinedAdversaryUnobservable

-- 18b. Устойчивость доставки к ограниченному PoW-флуду активного противника
#print axioms QBnet.boundedFloodingDeliveryResilience

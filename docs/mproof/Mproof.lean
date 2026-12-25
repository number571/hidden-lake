import Mproof.QBnet

-- Раздел 3: Постоянство объёма трафика
#print axioms QBnet.constantTrafficVolume

-- Раздел 4: Анонимность отправителя (базовая модель)
#print axioms QBnet.trafficIndistinguishableFromNoise

-- Раздел 5: Адаптивный планировщик и ненаблюдаемость переполнения очередей
#print axioms QBnet.adaptiveTrafficIndistinguishable

-- Раздел 6: Глобальная ненаблюдаемость сети и анонимность получателя
#print axioms QBnet.networkTrafficIndistinguishable
#print axioms QBnet.receiverAnonymity

-- Раздел 7: Адаптивная несвязываемость запросов и ответов (Payload64)
#print axioms QBnet.adaptiveNetworkUnobservable
#print axioms QBnet.adaptiveRequestResponseUnlinkable

-- Раздел 8: Устойчивость к компрометации узлов (инсайдерский противник)
#print axioms QBnet.insiderReceiverAnonymity

-- Раздел 9: Завершаемость flooding-рассылки
#print axioms QBnet.floodingTerminates

-- Раздел 10: Достижимость пути, гарантированная доставка и приём в очередь
#print axioms QBnet.floodingReachesPath
#print axioms QBnet.guaranteedDelivery
#print axioms QBnet.boundedQueueAdmission

-- Раздел 11: Однотактовая flooding-ретрансляция с дедупликацией
#print axioms QBnet.dedupRelayTickUnobservable

-- Раздел 12: Многотактовая flooding-ретрансляция и глобальный наблюдатель
#print axioms QBnet.runSymNetworkValidEnv
#print axioms QBnet.globalFloodingIndistinguishable
#print axioms QBnet.globalFloodingReceiverAnonymity

-- Раздел 13: Активный MITM-противник (задержки, блокировки, инъекции)
#print axioms QBnet.runActiveNetworkValidEnv
#print axioms QBnet.activeAdversaryUnobservable
